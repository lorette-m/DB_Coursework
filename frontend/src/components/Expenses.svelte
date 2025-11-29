<script lang="ts">
    import { GetExpenses, AddExpense, DeleteExpense, UpdateExpense } from "../../wailsjs/go/backend/ExpensesService"; // <-- Импорт DeleteExpense
    import { GetCategories } from "../../wailsjs/go/backend/CategoryService";

    // Переменные для данных
    let expenses = [];
    let cats = [];
    let filteredExpenses = [];

    // СОРТИРОВКА
    let sortKey = "id";
    let sortAsc = true;

    // ФОРМА РЕДАКТИРОВАНИЯ/ДОБАВЛЕНИЯ
    let showForm = false;
    // ИЗМЕНЕНИЕ: Просто объявляем переменную без указания типа
    let editID = null;
    let category = 0;
    let sum = 0;

    // Загрузка данных
    async function load() {
        expenses = await GetExpenses();
        cats = await GetCategories();
        applyFilters();
    }

    // ФУНКЦИЯ СОРТИРОВКИ
    function applyFilters() {
        filteredExpenses = expenses
            .slice() // Создаем копию массива
            .sort((a, b) => {
                const A = a[sortKey];
                const B = b[sortKey];

                if (A == null && B == null) return 0;
                if (A == null) return sortAsc ? -1 : 1;
                if (B == null) return sortAsc ? 1 : -1;

                // Для числовых полей и даты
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
        await AddExpense(category, sum);
        showForm = false;
        await load();
    }

    // ФУНКЦИЯ ОТКРЫТИЯ ФОРМЫ ДОБАВЛЕНИЯ
    function openAdd() {
        editID = null;
        category = cats.length > 0 ? cats[0].id : 0;
        sum = 0;
        showForm = true;
    }

    // ФУНКЦИЯ ОТКРЫТИЯ ФОРМЫ РЕДАКТИРОВАНИЯ
    function openEdit(ex) {
        editID = ex.id;
        category = ex.expense_item_id;
        sum = ex.amount;
        showForm = true;
    }

    // ОБЪЕДИНЕННАЯ ФУНКЦИЯ СОХРАНЕНИЯ (ADD И UPDATE)
    async function save() {
        try {
            if (editID === null) {
                // Добавление
                await AddExpense(category, sum);
            } else {
                // Редактирование
                await UpdateExpense(editID, category, sum);
            }
            showForm = false;
            await load();
        } catch (e) {
            console.error("Save error:", e);
            alert("Ошибка при сохранении: " + e.message);
        }
    }

    // ФУНКЦИЯ УДАЛЕНИЯ РАСХОДА
    async function remove(id) {
        if (confirm("Удалить этот расход?")) {
            try {
                await DeleteExpense(id);
                await load();
            } catch (e) {
                console.error("DeleteExpense error:", e);
                alert("Ошибка при удалении: " + e.message);
            }
        }
    }

    load();
</script>

<h2>Расходы</h2>
<button on:click={openAdd}>Добавить</button> {#if showForm}
    <div class="form">
        <select bind:value={category}>
            {#each cats as c}
                <option value={c.id}>{c.name}</option>
            {/each}
        </select>

        <input type="number" placeholder="сумма" bind:value={sum}>

        <button on:click={save}>OK</button>
        <button on:click={() => showForm=false}>Отмена</button>
    </div>
{/if}

<table>
    <tr>
        <th on:click={() => setSort("id")}>ID</th>
        <th on:click={() => setSort("expense_item_id")}>Категория</th>
        <th on:click={() => setSort("amount")}>Сумма</th>
        <th on:click={() => setSort("charge_date")}>Дата</th>
        <th></th>
    </tr>
    {#each filteredExpenses as ex}
        <tr>
            <td>{ex.id}</td>
            <td>{ex.expense_item_id}</td>
            <td>{ex.amount}</td>
            <td>{new Date(ex.charge_date).toLocaleString()}</td>
            <td>
                <button on:click={() => openEdit(ex)}>Изм.</button> <button on:click={() => remove(ex.id)}>Уд.</button>
            </td>
        </tr>
    {/each}
</table>

<style>
    table { width:100%; border-collapse: collapse; }
    td,th { padding:6px; border:1px solid #ccc; }
    .form { display:flex; gap:10px; margin-top:10px; }
    th { cursor: pointer; user-select: none; }
</style>