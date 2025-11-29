<script lang="ts">
    import { GetUsers, DeleteUser, CreateUser } from "../../wailsjs/go/backend/UserService";
    import { onMount } from "svelte";

    let users = [];
    let username = "";
    let password = "";
    let role = "user";

    let showForm = false;

    async function load() {
        users = await GetUsers();
    }

    async function add() {
        await CreateUser(username, password, role);
        showForm = false;
        await load();
    }

    async function remove(id) {
        await DeleteUser(id);
        await load();
    }

    onMount(load);
</script>

<h2>Пользователи</h2>

<button on:click={() => showForm = true}>Добавить</button>

{#if showForm}
    <div class="form">
        <input placeholder="логин" bind:value={username}>
        <input placeholder="пароль" bind:value={password}>
        <select bind:value={role}>
            <option value="user">user</option>
            <option value="admin">admin</option>
        </select>
        <button on:click={add}>Сохранить</button>
        <button on:click={() => showForm = false}>Отмена</button>
    </div>
{/if}

<table>
    <tr><th>ID</th><th>Логин</th><th>Роль</th><th></th></tr>
    {#each users as u}
        <tr>
            <td>{u.id}</td>
            <td>{u.username}</td>
            <td>{u.role}</td>
            <td><button on:click={() => remove(u.id)}>Удалить</button></td>
        </tr>
    {/each}
</table>

<style>
    table { width: 100%; border-collapse: collapse; margin-top: 20px; }
    td, th { border:1px solid #ccc; padding:6px; }
    .form { display:flex; gap:10px; margin:10px 0; }
</style>
