<script lang="ts">
    import { Login as BackendLogin } from "../../wailsjs/go/backend/Auth";
    import { login } from "../stores/auth";

    let username = "";
    let password = "";
    let error = "";

    async function handleLogin() {
        error = "";
        const r = await BackendLogin(username, password);

        if (!r.success) {
            error = "Неверный логин или пароль";
            return;
        }

        login(r.role);
    }
</script>

<div class="login">
    <h1>Вход</h1>

    {#if error}
        <div class="error">{error}</div>
    {/if}

    <input placeholder="Логин" bind:value={username}>
    <input type="password" placeholder="Пароль" bind:value={password}>

    <button on:click={handleLogin}>Войти</button>
</div>

<style>
    .login { width: 300px; margin: 60px auto; display: flex; flex-direction: column; gap: 12px; }
    input { padding: 8px; }
    .error { color: red; }
</style>
