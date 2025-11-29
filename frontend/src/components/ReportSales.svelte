<script lang="ts">
    import { SalesTotal } from "../../wailsjs/go/backend/ReportService";

    let total = 0;

    async function load() {
        total = await SalesTotal();
    }

    load();
</script>

<h2>Отчёт по продажам</h2>

<p>Общая сумма продаж: <strong>{total}</strong></p>
