<script lang="ts">
    import { onMount } from "svelte";
    import { getAppContext } from "$lib/audioState.svelte";
    const { ai } = getAppContext();
    import Card from "../ui/Card.svelte";
    import Button from "../ui/Button.svelte";
    import { Languages, Users, RotateCcw, Ban, CheckCircle2 } from "lucide-svelte";

    import { fetchWithSync } from "$lib/utils/api";

    type Provider = "openai" | "gemini";
    type Settings = { provider: Provider, prompt: string, model: string, openai: boolean, gemini: boolean };
    let saved = $state<Settings>();
    let provider = $state<Provider>("openai");
    let prompt = $state("");
    let busy = $state(false);
    let error = $state("");
    const dirty = $derived(saved && (saved.provider !== provider || saved.prompt !== prompt));

    async function settings(save = false) {
        busy = true;
        error = "";
        try {
            const response = await fetchWithSync("/api/ai/provider", save ? {
                method: "POST",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify({ provider, prompt })
            } : {});
            const data = await response.json();
            if (!response.ok) throw new Error(data.error || "Could not load AI settings");
            saved = data;
            provider = data.provider;
            prompt = data.prompt;
        } catch (e) {
            error = e instanceof Error ? e.message : "Could not update AI settings";
        } finally {
            busy = false;
        }
    }

    let refreshing = $state(false);

    onMount(() => {
        void settings();
        void ai.fetchConfig();
        void ai.sync();
    });

    async function handleRefresh() {
        if (refreshing) return;
        refreshing = true;
        try {
            await ai.refreshAIStreams();
            if (!dirty) await settings();
        } finally {
            refreshing = false;
        }
    }

    async function toggleMaster() {
        await ai.setAIMaster(!ai.aiMasterEnabled);
    }

    async function toggleKillswitch(langCode: string, currentlyBlocked: boolean) {
        await ai.toggleLanguageKillswitch(langCode, !currentlyBlocked);
    }

    let displayLanguages = $derived.by(() => {
        if (ai.languages && ai.languages.length > 0) {
            return ai.languages;
        }
        return ai.aiConfig.languages.map(l => ({
            code: l.code,
            name: l.name,
            blocked: true,
            active: false,
            listeners: 0
        }));
    });
</script>

<Card 
    title="AI Translation Controls" 
    description="Manage live AI translation pipelines, per-language killswitches, and listener feeds."
>
    <div class="space-y-4">
        <div class="flex flex-wrap items-center justify-between gap-3 p-3.5 rounded-lg border border-border bg-muted/20">
            <div class="flex items-center gap-3">
                <div class="h-2.5 w-2.5 rounded-full {ai.aiMasterEnabled ? 'bg-primary' : 'bg-muted-foreground'}"></div>
                <div>
                    <p class="text-xs font-medium text-muted-foreground">Master Control</p>
                    <p class="text-sm font-semibold text-foreground">{ai.aiMasterEnabled ? 'AI Translation Enabled' : 'AI Translation Disabled'}</p>
                </div>
            </div>
            <div class="flex items-center gap-2">
                <Button 
                    variant="outline"
                    size="sm"
                    onclick={handleRefresh}
                    disabled={refreshing}
                    title="Refresh AI streams and listener metrics"
                >
                    <RotateCcw class="w-3.5 h-3.5 mr-1.5 {refreshing ? 'animate-spin' : ''}" />
                    {refreshing ? "Refreshing..." : "Refresh"}
                </Button>
                <Button 
                    variant={ai.aiMasterEnabled ? "destructive" : "primary"}
                    size="sm"
                    onclick={toggleMaster}
                    disabled={!ai.aiMasterEnabled && (busy || !saved || !saved[provider] || dirty)}
                >
                    {ai.aiMasterEnabled ? "Disable AI" : "Enable AI"}
                </Button>
            </div>
        </div>

        {#if saved}
            <fieldset disabled={busy || ai.aiMasterEnabled} class="space-y-3 rounded-lg border border-border p-3.5 text-sm">
                <label class="block font-medium">
                    Translation provider
                    <select class="mt-1 block w-full rounded-md border border-border bg-background p-2 disabled:opacity-70" bind:value={provider}>
                        <option value="openai">OpenAI</option>
                        <option value="gemini">Gemini · {saved.model}</option>
                    </select>
                </label>
                {#if provider === "gemini"}
                    <label class="block font-medium">
                        Translation prompt (optional)
                        <textarea bind:value={prompt} maxlength="4000" rows="3"
                            class="mt-1 block w-full rounded-md border border-border bg-background p-2 font-normal"
                            placeholder="This is an English sermon at a Baptist church. Use familiar biblical terminology and preserve Scripture references."></textarea>
                    </label>
                {:else}
                    <p class="text-xs text-muted-foreground">OpenAI uses general Portuguese for both feeds. Choose Gemini for regional accents. Prompts apply only to Gemini.</p>
                {/if}
                {#if !saved[provider]}
                    <p class="text-xs text-destructive">Add {provider}_api_key to config.yaml and restart Abel to use this provider.</p>
                {/if}
                <div class="flex flex-wrap items-center justify-between gap-2">
                    <p class="text-xs text-muted-foreground">
                        {ai.aiMasterEnabled ? "Disable AI before editing." : "Changes last until Abel restarts. Set startup defaults in config.yaml."}
                    </p>
                    <Button size="sm" disabled={!dirty || !saved[provider] || busy} onclick={() => settings(true)}>Apply settings</Button>
                </div>
            </fieldset>
        {/if}
        {#if error}<p role="alert" class="text-sm text-destructive">{error}</p>{/if}
        {#if displayLanguages.length === 0}
            <div class="py-8 flex flex-col items-center justify-center text-muted-foreground space-y-2 border border-dashed border-border/60 rounded-lg">
                <Languages class="w-6 h-6 opacity-40" />
                <p class="text-xs font-medium">No configured translation languages</p>
            </div>
        {:else}
            <div class="space-y-2">
                <div class="flex items-center justify-between px-1 text-xs font-medium text-muted-foreground">
                    <span>Configured Languages & Feeds</span>
                    <span>Kill</span>
                </div>
                {#each displayLanguages as lang (lang.code)}
                    <div class="flex items-center justify-between p-3 border rounded-lg transition-colors {lang.blocked ? 'bg-destructive/5 border-destructive/30' : 'bg-muted/15 border-border'}">
                        <div class="flex items-center gap-3">
                            <div class="w-8 h-8 rounded-md flex items-center justify-center font-bold uppercase text-xs {lang.blocked ? 'bg-destructive/15 text-destructive border border-destructive/20' : 'bg-primary/10 text-primary border border-primary/20'}">
                                {lang.code.substring(0, 2)}
                            </div>
                            <div>
                                <div class="flex items-center gap-2">
                                    <p class="font-medium text-sm text-foreground capitalize">{lang.name}</p>
                                    {#if lang.blocked}
                                        <span class="inline-flex items-center gap-1 text-[10px] font-semibold uppercase px-1.5 py-0.5 rounded bg-destructive/15 text-destructive border border-destructive/20">
                                            <Ban class="w-2.5 h-2.5" /> Blocked
                                        </span>
                                    {:else if lang.active}
                                        <span class="inline-flex items-center gap-1 text-[10px] font-semibold uppercase px-1.5 py-0.5 rounded bg-primary/15 text-primary border border-primary/20">
                                            <CheckCircle2 class="w-2.5 h-2.5" /> Active
                                        </span>
                                    {/if}
                                </div>
                                <div class="flex items-center gap-1.5 text-xs text-muted-foreground">
                                    <Users class="w-3 h-3" />
                                    <span>{lang.listeners} {lang.listeners === 1 ? 'listener' : 'listeners'}</span>
                                </div>
                            </div>
                        </div>

                        <Button
                            variant={lang.blocked ? "outline" : "destructive"}
                            size="sm"
                            class="text-xs"
                            onclick={() => toggleKillswitch(lang.code, lang.blocked)}
                            title={lang.blocked ? "Unblock language translation" : "Kill: block language translation"}
                        >
                            {#if lang.blocked}
                                Unblock
                            {:else}
                                <Ban class="w-3.5 h-3.5 mr-1" /> Kill
                            {/if}
                        </Button>
                    </div>
                {/each}
            </div>
        {/if}
    </div>
</Card>
