<script>
    import { loggedIn } from "./stores/auth";
    import { currentPage } from "./stores/page";

    import Login from "./components/Login.svelte";
    import Menu from "./components/Menu.svelte";

    import Users from "./components/Users.svelte";
    import Storage from "./components/Storage.svelte";
    import ExpenseCategories from "./components/ExpenseCategories.svelte";
    import Sales from "./components/Sales.svelte";
    import Expenses from "./components/Expenses.svelte";
    import ReportSales from "./components/ReportSales.svelte";
    import ReportExpenses from "./components/ReportExpenses.svelte";
</script>

{#if $loggedIn}
    <div class="layout">
        <Menu />

        <div class="content">
            {#if $currentPage === "users"} <Users />
            {:else if $currentPage === "storage"} <Storage />
            {:else if $currentPage === "categories"} <ExpenseCategories />
            {:else if $currentPage === "sales"} <Sales />
            {:else if $currentPage === "expenses"} <Expenses />
            {:else if $currentPage === "report_sales"} <ReportSales />
            {:else if $currentPage === "report_expenses"} <ReportExpenses />
            {:else}
                <h2>Выберите раздел</h2>
            {/if}
        </div>
    </div>
{:else}
    <Login />
{/if}

<style>
    .layout { display:flex; }
    .content { flex:1; padding:20px; }
</style>
