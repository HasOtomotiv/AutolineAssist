import { ref, watch } from "vue";
import { sirketler } from "./data/companies.json";
import { loadSetting, saveSetting } from "./storage";

/** Options for the company drop-downs. The value is the Autoline PC/SO company code. */
export const companies = sirketler.map(({ kod, ad }) => ({ value: kod, label: `${kod} – ${ad}` }));

const saved = loadSetting("location");

/** Selected company code, the same on every page and remembered in this browser. */
export const selectedLocation = ref<string | null>(companies.some((c) => c.value === saved) ? saved : null);

watch(selectedLocation, (value) => {
    if (value) saveSetting("location", value);
});
