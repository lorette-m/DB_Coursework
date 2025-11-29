import { writable } from "svelte/store";

export const loggedIn = writable(false);
export const role = writable("user");

export function login(r) {
    loggedIn.set(true);
    role.set(r);
}

export function logout() {
    loggedIn.set(false);
    role.set("user");
}
