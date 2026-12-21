package openai

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"abel/src/backend/lib/config"
	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGeminiStream(t *testing.T) {
	for _, tc := range []struct {
		lang, code, caption string
		original            bool
	}{
		{"pt", "pt-PT", "Graça", false},
		{"Português (Brasil)", "pt-BR", "Graça", false},
		{"en", "en", "Grace", true},
	} {
		t.Run(tc.code, func(t *testing.T) {
			cfg := &config.Config{GeminiAPIKey: "test-key", GeminiTranslateModel: "gemini-4-live-translate", AIOriginalLanguage: "en", SampleRate: 48000, AILanguages: []config.AILanguage{{Code: "pt-BR", Name: "Português (Brasil)"}}}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "test-key", r.Header.Get("x-goog-api-key"))
				assert.Empty(t, r.URL.RawQuery)
				assert.Empty(t, r.Header.Get("Authorization"))
				var upgrader websocket.Upgrader
				conn, err := upgrader.Upgrade(w, r, nil)
				if !assert.NoError(t, err) {
					return
				}
				defer conn.Close()
				conn.SetReadDeadline(time.Now().Add(3 * time.Second))
				var msg struct {
					Setup struct {
						Model             string
						SystemInstruction struct{ Parts []struct{ Text string } }
						GenerationConfig  struct {
							TranslationConfig struct {
								TargetLanguageCode string
								EchoTargetLanguage bool
							}
						}
					}
				}
				if !assert.NoError(t, conn.ReadJSON(&msg)) {
					return
				}
				assert.Equal(t, "models/gemini-4-live-translate", msg.Setup.Model)
				assert.Equal(t, tc.code, msg.Setup.GenerationConfig.TranslationConfig.TargetLanguageCode)
				assert.Equal(t, tc.original, msg.Setup.GenerationConfig.TranslationConfig.EchoTargetLanguage)
				if assert.Len(t, msg.Setup.SystemInstruction.Parts, 1) {
					assert.Equal(t, "Baptist sermon", msg.Setup.SystemInstruction.Parts[0].Text)
				}
				conn.WriteJSON(map[string]any{"setupComplete": struct{}{}})
				var frame struct {
					RealtimeInput struct {
						Audio struct {
							MimeType string
							Data     []byte
						}
					}
				}
				if !assert.NoError(t, conn.ReadJSON(&frame)) {
					return
				}
				assert.Equal(t, "audio/pcm;rate=16000", frame.RealtimeInput.Audio.MimeType)
				assert.Len(t, frame.RealtimeInput.Audio.Data, 3200)
				conn.WriteMessage(websocket.TextMessage, []byte(`{"serverContent":{"inputTranscription":{"text":"Grace"},"outputTranscription":{"text":"Graça"},"modelTurn":{"parts":[{"inlineData":{"data":"/38="}}]}}}`))
				conn.WriteMessage(websocket.TextMessage, []byte(`{"goAway":{"timeLeft":"50s"}}`))
			}))
			defer server.Close()
			ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
			defer cancel()
			s := &RealtimeSession{Language: tc.lang, ctx: ctx, AudioIn: make(chan []byte, 1), AudioOut: make(chan []float32, 1)}
			s.AudioIn <- providerPCM(make([]float32, 9600), nil, cfg, true)
			var got string
			g := geminiClient{cfg: cfg, original: tc.original, prompt: "Baptist sermon", endpoint: "ws" + strings.TrimPrefix(server.URL, "http"), broadcast: func(v string) { got += v }}
			require.ErrorContains(t, g.stream(s), "session ending")
			assert.Equal(t, tc.caption, got)
			if tc.original {
				assert.Empty(t, s.AudioOut)
			} else {
				require.Len(t, s.AudioOut, 1)
				assert.Len(t, <-s.AudioOut, 4)
			}
			g.prompt = ""
			assert.NotContains(t, g.setup(tc.lang)["setup"], "systemInstruction")
		})
	}
	for _, code := range []string{"pt", "pt-PT", "pt-BR"} {
		assert.Equal(t, "pt", openAITarget(code))
	}
}
