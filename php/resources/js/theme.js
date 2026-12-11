import { ref } from "vue";

/*
  Colour theme preference: "light", "dark" or "auto" (follow the OS).
  Stored in localStorage under "theme". The inline script in app.blade.php
  applies the same logic before first paint so there's no flash; this module
  keeps it in sync when the visitor changes it from the footer switch.
*/

const STORAGE_KEY = "theme";
const DEFAULT_THEME = "light";
const media = window.matchMedia("(prefers-color-scheme: dark)");

function read() {
    try {
        const value = localStorage.getItem(STORAGE_KEY);
        return ["light", "dark", "auto"].includes(value) ? value : DEFAULT_THEME;
    } catch {
        return DEFAULT_THEME;
    }
}

function apply(pref) {
    const el = document.documentElement;

    // The manage pages have no dark styles, so they always stay light.
    const dark = !el.hasAttribute("data-force-light") &&
        (pref === "dark" || (pref === "auto" && media.matches));

    el.classList.toggle("dark", dark);
    el.classList.toggle("light", !dark);
    el.style.colorScheme = dark ? "dark" : "light";
}

const theme = ref(read());

media.addEventListener("change", () => {
    if (theme.value === "auto") apply("auto");
});

export function useTheme() {
    function setTheme(pref) {
        theme.value = pref;
        try {
            localStorage.setItem(STORAGE_KEY, pref);
        } catch {
            // Private mode or blocked storage: the choice just won't persist.
        }
        apply(pref);
    }

    return { theme, setTheme };
}
