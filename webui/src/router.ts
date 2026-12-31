import { createRouter, createWebHashHistory } from "vue-router";
import EInvoiceInfoView from "./views/EInvoiceInfoView.vue";
import HomeView from "./views/HomeView.vue";
import InvoiceCompareView from "./views/InvoiceCompareView.vue";
import PartsExportView from "./views/PartsExportView.vue";

// Hash history: the Go file server has no SPA fallback, so a reload on a
// path such as /efaturainfo would return 404 with HTML5 history.
export const router = createRouter({
    history: createWebHashHistory(),
    routes: [
        { path: "/", component: HomeView },
        { path: "/efaturainfo", component: EInvoiceInfoView },
        { path: "/yedparexport", component: PartsExportView },
        { path: "/invoicecompare", component: InvoiceCompareView },
        { path: "/:pathMatch(.*)*", redirect: "/" },
    ],
});
