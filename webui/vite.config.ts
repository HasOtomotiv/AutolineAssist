import { defineConfig } from "vite";
import vue from "@vitejs/plugin-vue";
import Components from "unplugin-vue-components/vite";
import { PrimeVueResolver } from "@primevue/auto-import-resolver";

// https://vitejs.dev/config/
export default defineConfig({
    // Must match basePath in cmd/main.go
    base: "/AutolineAssist/",
    plugins: [
        vue(),
        Components({
            resolvers: [PrimeVueResolver()],
        }),
    ],
    server: {
        // Go backend (see port in autolineassist.toml)
        proxy: { "/AutolineAssist/api": "http://localhost:8080" },
    },
});
