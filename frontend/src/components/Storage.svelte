<script>
    import {
        GetItems,
        AddItem,
        UpdateItem,
        DeleteItem
    } from "../../wailsjs/go/backend/StorageService";
    import { onMount } from "svelte";

    let items = [];
    let filtered = [];

    // фильтр
    let search = "";

    // сортировка
    let sortKey = "id";
    let sortAsc = true;

    // форма
    let showForm = false;
    let edit = null;
    let name = "";
    let qty = 0;
    let amount = 0;

    async function load() {
        try {
            items = await GetItems();
            applyFilters();
            console.log("Loaded items:", items);
        } catch (e) {
            console.error("GetItems error:", e);
        }
    }

    function applyFilters() {
        filtered = items
            .filter(x => {
                if (!search) return true;
                return String(x.name).toLowerCase().includes(search.toLowerCase());
            })
            .sort((a, b) => {
                const A = a[sortKey];
                const B = b[sortKey];
                if (A == null && B == null) return 0;
                if (A == null) return sortAsc ? -1 : 1;
                if (B == null) return sortAsc ? 1 : -1;
                if (typeof A === "string" && typeof B === "string") {
                    if (A.toLowerCase() < B.toLowerCase()) return sortAsc ? -1 : 1;
                    if (A.toLowerCase() > B.toLowerCase()) return sortAsc ? 1 : -1;
                    return 0;
                }
                if (A < B) return sortAsc ? -1 : 1;
                if (A > B) return sortAsc ? 1 : -1;
                return 0;
            });
    }

    function setSort(key) {
        if (sortKey === key) sortAsc = !sortAsc;
        else {
            sortKey = key;
            sortAsc = true;
        }
        applyFilters();
    }

    function openAdd() {
        edit = null;
        name = ""; qty = 0; amount = 0;
        showForm = true;
    }

    function openEdit(x) {
        edit = x.id;
        name = x.name;
        qty = x.qty;
        amount = x.amount;
        showForm = true;
    }

    async function save() {
        try {
            if (edit === null) await AddItem(name, qty, amount);
            else await UpdateItem(edit, qty, amount);
            showForm = false;
            await load();
        } catch (e) {
            console.error("Save error:", e);
        }
    }

    async function remove(id) {
        if (confirm("Удалить?")) {
            try {
                await DeleteItem(id);
                await load();
            } catch (e) {
                console.error("Delete error:", e);
            }
        }
    }

    onMount(load);
</script>

<h2>Склад</h2>

<div class="controls">
    <input placeholder="Поиск..." bind:value={search} on:input={applyFilters} />
    <button on:click={openAdd}>Добавить</button>
</div>

{#if showForm}
    <div class="form">
        <input placeholder="Название" bind:value={name}>
        <input placeholder="Кол-во" type="number" bind:value={qty}>
        <input placeholder="Цена" type="number" bind:value={amount}>
        <button on:click={save}>OK</button>
        <button on:click={() => showForm=false}>Отмена</button>
    </div>
{/if}

<table>
    <tr>
        <th on:click={() => setSort("id")}>ID</th>
        <th on:click={() => setSort("name")}>Название</th>
        <th on:click={() => setSort("qty")}>Кол-во</th>
        <th on:click={() => setSort("amount")}>Цена</th>
        <th></th>
    </tr>

    {#each filtered as x}
        <tr>
            <td>{x.id}</td>
            <td>{x.name}</td>
            <td>{x.qty}</td>
            <td>{x.amount}</td>
            <td>
                <button on:click={() => openEdit(x)}>Изм.</button>
                <button on:click={() => remove(x.id)}>Уд.</button>
            </td>
        </tr>
    {/each}
</table>

<style>
    .controls { display:flex; gap:10px; margin-bottom:10px; align-items:center; }
    .form { display:flex; gap:10px; margin-top:10px; }
    table { width:100%; border-collapse: collapse; margin-top:10px; }
    td,th { padding:6px; border:1px solid #ccc; text-align:left; }
    th { cursor: pointer; user-select: none; }
</style>
