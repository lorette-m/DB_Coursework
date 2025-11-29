<script lang="ts">
    import {
        GetCategories,
        AddCategory,
        DeleteCategory
    } from "../../wailsjs/go/backend/CategoryService";
    import { onMount } from "svelte";

    // Переменные для данных
    let cats = [];
    let filteredCats = []; // Для отсортированных данных

    // СОРТИРОВКА
    let sortKey = "id";
    let sortAsc = true;

    // Форма
    let name = "";
    let showForm = false;

    // Загрузка данных
    async function load() {
        cats = await GetCategories();
        applyFilters(); // Вызываем после загрузки
    }

    // ФУНКЦИЯ СОРТИРОВКИ
    function applyFilters() {
        filteredCats = cats
            .slice() // Создаем копию массива
            .sort((a, b) => {
                const A = a[sortKey];
                const B = b[sortKey];

                if (A == null && B == null) return 0;
                if (A == null) return sortAsc ? -1 : 1;
                if (B == null) return sortAsc ? 1 : -1;

                // Специальная обработка для строкового поля 'name'
                if (typeof A === "string" && typeof B === "string") {
                    if (A.toLowerCase() < B.toLowerCase()) return sortAsc ? -1 : 1;
                    if (A.toLowerCase() > B.toLowerCase()) return sortAsc ? 1 : -1;
                    return 0;
                }

                // Для числового поля 'id'
                if (A < B) return sortAsc ? -1 : 1;
                if (A > B) return sortAsc ? 1 : -1;
                return 0;
            });
    }

    // ФУНКЦИЯ ИЗМЕНЕНИЯ СОРТИРОВКИ
    function setSort(key) {
        if (sortKey === key) sortAsc = !sortAsc;
        else {
            sortKey = key;
            sortAsc = true;
        }
        applyFilters();
    }

    async function add() {
        await AddCategory(name);
        name = "";
        showForm = false;
        await load();
    }

    async function remove(id) {
        await DeleteCategory(id);
        await load();
    }

    onMount(load);
</script>

<h2>Статьи расходов</h2>
<button on:click={() => showForm = true}>Добавить</button>

{#if showForm}
    <div class="form">
        <input placeholder="Название" bind:value={name}>
        <button on:click={add}>OK</button>
        <button on:click={() => showForm=false}>Отмена</button>
    </div>
{/if}

<table>
    <tr>
        <th on:click={() => setSort("id")}>ID</th>
        <th on:click={() => setSort("name")}>Название</th>
        <th></th>
    </tr>
    {#each filteredCats as c}
        <tr>
            <td>{c.id}</td>
            <td>{c.name}</td>
            <td><button on:click={() => remove(c.id)}>Удалить</button></td>
        </tr>
    {/each}
</table>

<style>
    table { border-collapse: collapse; width:100%; margin-top:10px; }
    td,th { border:1px solid #ccc; padding:6px; }
    .form { display:flex; gap:10px; margin-top:10px; }
    th { cursor: pointer; user-select: none; } /* Стиль для кликабельности */
</style>