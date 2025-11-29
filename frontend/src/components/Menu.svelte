<script>
    import { role, logout } from "../stores/auth";
    import { currentPage } from "../stores/page";
</script>

<nav class="menu">
    <ul>
        <li class="title">СПРАВОЧНИКИ</li>
        <li><button on:click={() => currentPage.set("storage")}>Склад</button></li>
        <li><button on:click={() => currentPage.set("categories")}>Статьи расходов</button></li>

        {#if $role === "admin"}
            <li><button on:click={() => currentPage.set("users")}>Пользователи</button></li>
        {/if}

        <li class="title">ЖУРНАЛЫ</li>
        <li><button on:click={() => currentPage.set("sales")}>Продажи</button></li>
        <li><button on:click={() => currentPage.set("expenses")}>Расходы</button></li>

        <li class="title">ОТЧЕТЫ</li>
        <li><button on:click={() => currentPage.set("report_sales")}>Отчёт по продажам</button></li>
        <li><button on:click={() => currentPage.set("report_expenses")}>Отчёт по расходам</button></li>

        <li class="title">
            <button on:click={logout}>Выход</button>
        </li>
    </ul>
</nav>

<style>
    .menu { width: 240px; background: #1f2937; color: white; height: 100vh; padding: 10px; }
    ul { padding: 0; list-style: none; }
    li { margin: 6px 0; }
    button { width: 100%; padding: 6px; background: #374151; color:white; border:none; border-radius: 5px; }
    button:hover { background: #4b5563; }
    .title { margin-top: 16px; opacity: .7; font-weight: bold; }
</style>
