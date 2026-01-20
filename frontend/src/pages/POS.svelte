<script>
    import { onMount } from 'svelte';
    import { GetProducts, Checkout } from '../../wailsjs/go/main/App';
    import { receiptData } from '../stores/receiptStore'; 

    let products = [];
    let cart = []; 
    let categories = ['Hot Coffee', 'Cold Coffee', 'Fresh Fruit', 'Milkshakes', 'Ice Cream'];
    let activeCategory = 'Hot Coffee';
    let showSuccess = false;
    let lastTotal = 0; 

    async function load() { products = await GetProducts() || []; }
    onMount(load);

    $: filteredProducts = products.filter(p => p.category === activeCategory);
    $: total = cart.reduce((sum, item) => sum + (item.product.price_cents * item.qty), 0);

    function addToCart(product) {
        let existing = cart.find(x => x.product.id === product.id);
        if (existing) { existing.qty++; cart = cart; } 
        else { cart = [...cart, { product: product, qty: 1 }]; }
    }

    function removeFromCart(index) { cart.splice(index, 1); cart = cart; }

    async function handleCheckout() {
        if (cart.length === 0) return alert("Cart is empty!");
        let payload = cart.map(c => ({ product_id: c.product.id, qty: c.qty }));
        try {
            await Checkout(payload, total);
            lastTotal = total;
            receiptData.set({
                id: "ORD-" + Math.floor(Date.now() / 1000).toString().slice(-6),
                date: new Date().toLocaleString(),
                total: total / 100,
                items: JSON.parse(JSON.stringify(cart))
            });
            showSuccess = true;
        } catch (err) { alert("Checkout Failed: " + err); }
    }

    function finishSale() { cart = []; showSuccess = false; }
    function printReceipt() { window.print(); }
</script>

<div class="h-full flex gap-4 p-4 text-[#7a004b]">
    <div class="w-2/3 flex flex-col gap-4">
        <div class="flex gap-2 overflow-x-auto pb-2">
            {#each categories as cat}
                <button class="px-6 py-3 rounded-xl font-bold text-lg shadow-sm border transition-all {activeCategory === cat ? 'bg-[#e65195] text-white border-[#e65195] scale-105 shadow-pink-200' : 'bg-white text-[#7a004b] border-[#ec9ec4] hover:bg-[#fff0f6]'}" on:click={() => activeCategory = cat}>{cat}</button>
            {/each}
        </div>
        <div class="grid grid-cols-4 gap-4 overflow-y-auto content-start flex-1 p-1">
            {#each filteredProducts as p}
                <button on:click={() => addToCart(p)} class="bg-white hover:bg-[#fff0f6] border border-[#ec9ec4] p-4 rounded-xl flex flex-col justify-between h-32 shadow-sm hover:shadow-md transition-all active:scale-95 text-left group">
                    <span class="font-bold text-lg leading-tight text-[#7a004b] group-hover:text-[#e65195] transition-colors">{p.name}</span>
                    <span class="text-[#e65195] font-mono text-xl font-bold">{(p.price_cents / 100).toFixed(2)}</span>
                </button>
            {/each}
        </div>
    </div>
    <div class="w-1/3 bg-white rounded-xl flex flex-col border border-[#ec9ec4] shadow-xl">
        <div class="p-4 border-b border-[#ec9ec4] bg-[#fff0f6] rounded-t-xl"><h2 class="text-xl font-bold text-[#7a004b]">Current Order</h2></div>
        <div class="flex-1 overflow-y-auto p-2 bg-white">
            {#if cart.length === 0}
                <div class="h-full flex flex-col items-center justify-center text-[#ec9ec4]"><span class="text-4xl opacity-50 mb-2">🛒</span><p class="text-sm font-bold">Cart is empty</p></div>
            {/if}
            {#each cart as item, i}
                <div class="flex justify-between items-center p-3 mb-2 bg-[#fff0f6] border border-[#ec9ec4]/50 rounded-lg animate-in fade-in slide-in-from-right-4">
                    <div><div class="font-bold text-[#7a004b]">{item.product.name}</div><div class="text-xs text-[#e65195] font-bold">{(item.product.price_cents/100).toFixed(2)} x {item.qty}</div></div>
                    <div class="flex items-center gap-3"><span class="font-mono text-lg font-bold text-[#7a004b]">{((item.product.price_cents * item.qty)/100).toFixed(2)}</span><button on:click={() => removeFromCart(i)} class="text-red-400 hover:text-red-600 font-bold px-2">×</button></div>
                </div>
            {/each}
        </div>
        <div class="p-4 bg-[#fdf2f8] border-t border-[#ec9ec4] rounded-b-xl">
            <div class="flex justify-between items-end mb-4"><span class="text-[#7a004b] font-bold">Total Amount</span><span class="text-4xl font-bold text-[#e65195]">{(total / 100).toFixed(2)}</span></div>
            <button on:click={handleCheckout} disabled={cart.length === 0} class="w-full py-4 rounded-xl font-bold text-xl transition-all shadow-lg {cart.length > 0 ? 'bg-[#e65195] hover:bg-[#d63f85] text-white hover:scale-[1.02]' : 'bg-gray-200 text-gray-400 cursor-not-allowed'}">{cart.length > 0 ? 'PAY CASH' : 'NO ITEMS'}</button>
        </div>
    </div>
</div>

{#if showSuccess}
    <div class="fixed inset-0 bg-[#7a004b]/40 backdrop-blur-sm flex items-center justify-center z-50">
        <div class="bg-white p-8 rounded-2xl w-96 border-2 border-[#e65195] shadow-2xl text-center">
            <div class="text-6xl mb-4">✅</div>
            <h2 class="text-2xl font-bold text-[#7a004b] mb-1">Transaction Complete!</h2>
            <p class="text-[#ec9ec4] font-bold mb-6">Total: LKR {(lastTotal / 100).toFixed(2)}</p>
            <div class="flex flex-col gap-3">
                <button on:click={printReceipt} class="w-full py-3 bg-[#7a004b] hover:bg-[#5e003a] text-white rounded-xl font-bold text-lg shadow-lg flex items-center justify-center gap-2"><span>🖨️</span> Print Receipt</button>
                <button on:click={finishSale} class="w-full py-3 bg-[#fff0f6] text-[#e65195] border border-[#e65195] hover:bg-[#e65195] hover:text-white rounded-xl font-bold text-lg transition-all">Next Customer ➔</button>
            </div>
        </div>
    </div>
{/if}