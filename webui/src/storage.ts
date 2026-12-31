const prefix = "autolineassist.";

/** Reads a setting of this browser; null when there is none or storage is blocked. */
export function loadSetting(name: string): string | null {
    try {
        return localStorage.getItem(prefix + name);
    } catch {
        return null;
    }
}

/** Without storage the setting lasts until the page is closed. */
export function saveSetting(name: string, value: string) {
    try {
        localStorage.setItem(prefix + name, value);
    } catch {
        // Storage is blocked or full
    }
}
