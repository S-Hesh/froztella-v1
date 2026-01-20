<script>
    import { onMount } from 'svelte';
    import { receiptData } from '../stores/receiptStore'; // <-- FIXED IMPORT PATH
    import { 
        GetDailySales, GetMonthlySales, GetStockInRecords, 
        GenerateDailyPDF, GenerateMonthlyPDF, GenerateStockInPDF 
    } from '../../wailsjs/go/main/App';

    let activeTab = 'daily';
    let salesData = [];
    let stockData = [];

    async function loadData() {
        try {
            if (activeTab === 'daily') salesData = await GetDailySales() || [];
            else if (activeTab === 'monthly') salesData = await GetMonthlySales() || [];
            else if (activeTab === 'stockin') stockData = await GetStockInRecords() || [];
        } catch (e) { console.error(e); }
    }
    $: if(activeTab) loadData();
    onMount(loadData);

    async function downloadPDF(type) {
        try {
            let msg = "";
            if (type === 'daily') msg = await GenerateDailyPDF();
            else if (type === 'monthly') msg = await GenerateMonthlyPDF();
            else if (type === 'stock') msg = await GenerateStockInPDF();
            alert(msg);
        } catch (e) { alert("PDF Error: " + e); }
    }

    // Send report row to Print Engine
    function printRecord(row) {
        receiptData.set({
            id: row.id,
            date: new Date(row.time).toLocaleString(),
            total: row.total,
            itemsString: row.items_detail, 
            items: [] // No detailed array available here
        });
        setTimeout(() => window.print(), 100);
    }
</script>

<div class="h-full p-6 text-slate-200 flex flex-col">
    <div class="flex justify-between items-center mb-6">
        <h2 class="text-2xl font-bold text-white">Reports Center</h2>
        <div class="bg-slate-800 p-1 rounded-lg flex border border-slate-700">
            <button class="px-4 py-1.5 rounded-md text-sm font-medium transition-all {activeTab === 'daily' ? 'bg-blue-600 text-white' : 'text-slate-400 hover:text-white'}" on:click={() => activeTab = 'daily'}>Today's Sales</button>
            <button class="px-4 py-1.5 rounded-md text-sm font-medium transition-all {activeTab === 'monthly' ? 'bg-blue-600 text-white' : 'text-slate-400 hover:text-white'}" on:click={() => activeTab = 'monthly'}>Monthly Sales</button>
            <button class="px-4 py-1.5 rounded-md text-sm font-medium transition-all {activeTab === 'stockin' ? 'bg-blue-600 text-white' : 'text-slate-400 hover:text-white'}" on:click={() => activeTab = 'stockin'}>Stock In Records</button>
        </div>
    </div>

    <div class="flex-1 bg-slate-800/50 rounded-xl border border-slate-700 overflow-hidden flex flex-col">
        <div class="bg-slate-800 p-4 border-b border-slate-700 flex justify-between items-center">
            <span class="font-bold text-slate-300">
                {#if activeTab === 'daily'} Today's Transactions
                {:else if activeTab === 'monthly'} All Transactions (This Month)
                {:else} Stock Purchase History
                {/if}
            </span>
            <button on:click={() => downloadPDF(activeTab === 'stockin' ? 'stock' : activeTab)} class="bg-red-500 hover:bg-red-400 text-white px-4 py-1.5 rounded text-sm font-bold flex items-center gap-2 transition-all">
                <span>📄</span> Download PDF
            </button>
        </div>

        <div class="overflow-auto flex-1 p-0">
            <table class="w-full text-left">
                <thead class="bg-slate-800/50 text-slate-400 text-xs uppercase font-bold sticky top-0">
                    <tr>
                        <th class="p-4">ID</th>
                        <th class="p-4">Date / Time</th>
                        {#if activeTab === 'stockin'}
                            <th class="p-4">Material</th><th class="p-4">Supplier</th><th class="p-4">Qty Added</th><th class="p-4 text-right">Cost (LKR)</th>
                        {:else}
                            <th class="p-4 w-1/2">Items Sold</th><th class="p-4 text-right">Total Amount</th>
                        {/if}
                    </tr>
                </thead>
                <tbody class="divide-y divide-slate-700/30 text-sm">
                    {#if activeTab === 'stockin'}
                        {#each stockData as row}
                            <tr class="hover:bg-slate-700/20">
                                <td class="p-4 text-slate-500">#{row.id}</td>
                                <td class="p-4 font-mono text-slate-300">{new Date(row.time).toLocaleString('en-US', { year: 'numeric', month: 'short', day: '2-digit', hour: '2-digit', minute: '2-digit' })}</td>
                                <td class="p-4 font-medium text-white">{row.material_name}</td>
                                <td class="p-4 text-slate-400">{row.supplier_name}</td>
                                <td class="p-4 text-emerald-400">+{row.change}</td>
                                <td class="p-4 text-right font-mono">{(row.cost).toFixed(2)}</td>
                            </tr>
                        {/each}
                    {:else}
                        {#each salesData as row}
                            <tr class="hover:bg-slate-700/20">
                                <td class="p-4 text-slate-500">#{row.id}</td>
                                <td class="p-4 font-mono text-slate-300">{new Date(row.time).toLocaleString('en-US', { year: 'numeric', month: 'short', day: '2-digit', hour: '2-digit', minute: '2-digit' })}</td>
                                <td class="p-4 text-white">{row.items_detail}</td>
                                <td class="p-4 text-right font-mono text-blue-300">
                                    LKR {row.total.toFixed(2)}
                                    <button on:click={() => printRecord(row)} class="ml-2 text-xs bg-slate-700 hover:bg-slate-600 text-white px-2 py-1 rounded" title="Reprint Receipt">🖨️</button>
                                </td>
                            </tr>
                        {/each}
                    {/if}
                </tbody>
            </table>
        </div>
    </div>
</div>
