<script lang="ts">
    import { GetSales, AddSale, DeleteSale, UpdateSale } from "../../wailsjs/go/backend/SalesService"; // <-- Импорт DeleteSale
    import { GetItems } from "../../wailsjs/go/backend/StorageService";

    // Переменные для данных
    let sales = [];
    let items = [];
    let filteredSales = [];

    // СОРТИРОВКА
    let sortKey = "id";
    let sortAsc = true;

    // Форма добавления
    // ФОРМА РЕДАКТИРОВАНИЯ/ДОБАВЛЕНИЯ
    let showForm = false;
    // ИЗМЕНЕНИЕ: Просто объявляем переменную без указания типа
    let editID = null;
    let itemID = 0;
    let qty = 1;
    let sum = 0;

    // Загрузка данных
    async function load() {
        sales = await GetSales();
        items = await GetItems();
        applyFilters();
    }

    // ФУНКЦИЯ СОРТИРОВКИ И ФИЛЬТРАЦИИ
    function applyFilters() {
        filteredSales = sales
            .slice()
            .sort((a, b) => {
                const A = a[sortKey];
                const B = b[sortKey];

                if (A == null && B == null) return 0;
                if (A == null) return sortAsc ? -1 : 1;
                if (B == null) return sortAsc ? 1 : -1;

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
        await AddSale(itemID, qty, sum);
        showForm = false;
        await load();
    }

    // ФУНКЦИЯ ОТКРЫТИЯ ФОРМЫ РЕДАКТИРОВАНИЯ
    function openEdit(s) {
        editID = s.id;
        itemID = s.item_id;
        qty = s.quantity;
        sum = s.amount;
        showForm = true;
    }
    
    // ФУНКЦИЯ ОТКРЫТИЯ ФОРМЫ ДОБАВЛЕНИЯ
    function openAdd() {
        editID = null;
        itemID = items.length > 0 ? items[0].id : 0; // Устанавливаем разумное значение по умолчанию
        qty = 1;
        sum = 0;
        showForm = true;
    }


    // ОБЪЕДИНЕННАЯ ФУНКЦИЯ СОХРАНЕНИЯ (ADD И UPDATE)
    async function save() {
        try {
            if (editID === null) {
                // Добавление
                await AddSale(itemID, qty, sum);
            } else {
                // Редактирование
                await UpdateSale(editID, itemID, qty, sum);
            }
            showForm = false;
            await load();
        } catch (e) {
            console.error("Save error:", e);
            alert("Ошибка при сохранении: " + e.message);
        }
    }

    // ФУНКЦИЯ УДАЛЕНИЯ ПРОДАЖИ
    async function remove(id) {
        if (confirm("Вы уверены, что хотите удалить эту продажу и вернуть товар на склад?")) {
            try {
                await DeleteSale(id);
                await load();
            } catch (e) {
                console.error("DeleteSale error:", e);
                alert("Ошибка при удалении: " + e.message);
            }
        }
    }

    load();
</script>

<h2>Продажи</h2>
<button on:click={openAdd}>Добавить</button> {#if showForm}
    <div class="form">
        <select bind:value={itemID}>
            {#each items as it}
                <option value={it.id}>{it.name}</option>
            {/each}
        </select>

        <input type="number" placeholder="кол-во" bind:value={qty}>
        <input type="number" placeholder="сумма" bind:value={sum}>

        <button on:click={save}>OK</button>
        <button on:click={() => showForm=false}>Отмена</button>
    </div>
{/if}

<table>
    <tr>
        <th on:click={() => setSort("id")}>ID</th>
        <th on:click={() => setSort("item_id")}>Товар</th>
        <th on:click={() => setSort("quantity")}>Кол-во</th>
        <th on:click={() => setSort("amount")}>Сумма</th>
        <th on:click={() => setSort("sale_date")}>Дата</th>
        <th></th>
    </tr>

    {#each filteredSales as s}
        <tr>
            <td>{s.id}</td>
            <td>{s.item_id}</td>
            <td>{s.quantity}</td>
            <td>{s.amount}</td>
            <td>{new Date(s.sale_date).toLocaleString()}</td>
            <td>
                <button on:click={() => openEdit(s)}>Изм.</button> <button on:click={() => remove(s.id)}>Уд.</button>
            </td>
        </tr>
    {/each}
</table>

<style>
    table { width:100%; border-collapse: collapse; }
    td,th { padding:6px; border:1px solid #ccc; }
    th { cursor: pointer; user-select: none; }
    .form { display:flex; gap:10px; margin-top:10px; }
</style>