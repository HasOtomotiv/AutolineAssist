/** Prints in light colors even when dark mode is on, also for Ctrl+P. */
export function setupPrint() {
    const root = document.documentElement;
    let wasDark = false;
    window.addEventListener("beforeprint", () => {
        wasDark = root.classList.contains("p-dark");
        root.classList.remove("p-dark");
    });
    window.addEventListener("afterprint", () => {
        if (wasDark) root.classList.add("p-dark");
    });
}

export const printPage = () => window.print();
