# Autoline Assist Web UI

Based on the official PrimeVue `vite-ts-quickstart` example.

Vue 3 + TypeScript + PrimeVue 5 front end for Autoline Assist. Only the standard `primevue` components are used (no PrimeUI Pro, no PrimeBlocks).

## Run it

```bash
npm install
cp .env.example .env.local   # then enter the PrimeUI license key
npm run dev
```

The dev server forwards `/AutolineAssist/api` to the Go backend at `http://localhost:8080` (`vite.config.ts`).

`npm run build` writes `dist`, which `embed.go` embeds into the exe.

## Where to look

- `src/main.ts` sets up PrimeVue with the Aura preset.
- `src/router.ts` defines the pages in `src/views`.
- `src/api.ts` contains the backend calls.
- `vite.config.ts` adds `PrimeVueResolver`, so the templates use the components without import lines.
- `src/composables/useLayout.js` switches dark mode and changes the colors at runtime.

Read more in the [PrimeVue Vite guide](https://primevue.dev/vite).
