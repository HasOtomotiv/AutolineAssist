import "./assets/styles/main.css";

import { createApp } from "vue";
import PrimeVue from "primevue/config";
import Aura from "@primeuix/themes/aura";
import App from "./App.vue";
import { router } from "./router";
import { setupPrint } from "./print";
import { useLayout } from "./composables/useLayout";

const app = createApp(App);

app.use(PrimeVue, {
    license: import.meta.env.VITE_PRIMEVUE_LICENSE,
    theme: {
        preset: Aura,
        options: {
            darkModeSelector: ".p-dark",
        },
    },
});

app.use(router);
setupPrint();
useLayout().restoreTheme();

app.mount("#app");
