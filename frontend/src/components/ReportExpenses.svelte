<script lang="ts">
    import { ExpensesTotal } from "../../wailsjs/go/backend/ReportService";

    let total = 0;

    async function load() {
        total = await ExpensesTotal();
    }

    load();
</script>

<h2>Отчёт по расходам</h2>

<p>Общая сумма расходов: <strong>{total}</strong></p>
