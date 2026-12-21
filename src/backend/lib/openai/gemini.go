package openai

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"abel/src/backend/lib/config"
	"abel/src/backend/lib/state"
	"github.com/gorilla/websocket"
)

const geminiEndpoint = "wss://generativelanguage.googleapis.com/ws/google.ai.generativelanguage.v1beta.GenerativeService.BidiGenerateContent"

type geminiClient struct {
	cfg       *config.Config
	app       *state.AppState
	prompt    string
	original  bool
	broadcast func(string)
	endpoint  string
}

func (g geminiClient) setup(language string) map[string]any {
	code := g.cfg.ResolveLanguageCode(language)
	if g.original {
		code = g.cfg.AIOriginalLanguage
	}
	if code == "pt" {
		code = "pt-PT" // Keep the existing /pt feed for Portugal.
	}
	setup := map[string]any{
		"model": "models/" + strings.TrimPrefix(g.cfg.GeminiTranslateModel, "models/"),
		"generationConfig": map[string]any{
			"responseModalities": []string{"AUDIO"},
			"translationConfig":  map[string]any{"targetLanguageCode": code, "echoTargetLanguage": g.original},
		},
	}
	if g.original {
		setup["inputAudioTranscription"] = struct{}{}
	} else {
		setup["outputAudioTranscription"] = struct{}{}
	}
	if prompt := strings.TrimSpace(g.prompt); prompt != "" {
		setup["systemInstruction"] = map[string]any{"parts": []map[string]string{{"text": prompt}}}
	}
	return map[string]any{"setup": setup}
}

// Keep listener channels open across service disconnects and session lifetime limits.
func (g geminiClient) run(s *RealtimeSession) {
	backoff := reconnectMinBackoff
	for s.ctx.Err() == nil {
		start := time.Now()
		err := g.stream(s)
		if s.ctx.Err() != nil {
			return
		}
		if time.Since(start) > time.Minute {
			backoff = reconnectMinBackoff
		}
		slog.Warn("Gemini stream disconnected", "language", s.Language, "error", err, "retry_in", backoff)
		select {
		case <-s.ctx.Done():
			return
		case <-time.After(backoff):
		}
		backoff = min(2*backoff, reconnectMaxBackoff)
	}
}

func (g geminiClient) stream(s *RealtimeSession) error {
	endpoint := g.endpoint
	if endpoint == "" {
		endpoint = geminiEndpoint
	}
	header := http.Header{}
	header.Set("x-goog-api-key", g.cfg.GeminiAPIKey)
	conn, resp, err := websocket.DefaultDialer.DialContext(s.ctx, endpoint, header)
	if err != nil {
		if resp != nil {
			resp.Body.Close()
		}
		return err
	}
	defer conn.Close()
	stop := context.AfterFunc(s.ctx, func() { conn.Close() })
	defer stop()
	conn.SetReadDeadline(time.Now().Add(15 * time.Second))
	if err := conn.WriteJSON(g.setup(s.Language)); err != nil {
		return err
	}
	var ack struct{ SetupComplete *struct{} }
	if err := conn.ReadJSON(&ack); err != nil {
		return err
	}
	if ack.SetupComplete == nil {
		return errors.New("Gemini did not acknowledge setup")
	}
	conn.SetReadDeadline(time.Time{})

	// Join the reader before closing AudioOut or starting another connection.
	done := make(chan struct{})
	var readErr error
	go func() {
		defer close(done)
		readErr = g.receive(s, conn)
	}()
	defer func() { conn.Close(); <-done }()
	for {
		select {
		case <-done:
			return readErr
		case <-s.ctx.Done():
			return s.ctx.Err()
		case pcm := <-s.AudioIn:
			conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if err := conn.WriteJSON(map[string]any{"realtimeInput": map[string]any{
				"audio": map[string]any{"mimeType": "audio/pcm;rate=16000", "data": pcm},
			}}); err != nil {
				return err
			}
		}
	}
}

func (g geminiClient) receive(s *RealtimeSession, conn *websocket.Conn) error {
	for {
		var event struct {
			Error         *struct{}
			GoAway        *struct{}
			ServerContent struct {
				InputTranscription, OutputTranscription struct{ Text string }
				ModelTurn                               struct {
					Parts []struct{ InlineData struct{ Data string } }
				}
			}
		}
		if err := conn.ReadJSON(&event); err != nil {
			return err
		}
		if event.Error != nil {
			return errors.New("Gemini rejected the stream")
		}
		content := event.ServerContent
		if g.original {
			if text := content.InputTranscription.Text; text != "" {
				g.broadcast(text)
			}
		} else {
			if text := content.OutputTranscription.Text; text != "" {
				g.broadcast(text)
			}
			for _, part := range content.ModelTurn.Parts {
				if part.InlineData.Data == "" {
					continue
				}
				samples, err := DecodeAIDelta(part.InlineData.Data, g.app, g.cfg)
				if err != nil {
					return err
				}
				select {
				case s.AudioOut <- samples:
				default:
				}
			}
		}
		if event.GoAway != nil {
			return errors.New("Gemini session ending")
		}
	}
}
