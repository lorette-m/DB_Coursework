import { writable } from "svelte/store";

export const currentPage = writable("home");

export function navigate(page: string) {
    currentPage.set(page);
}
