<script>
    import { onMount } from 'svelte';
    import { 
        AddSupplier, UpdateSupplier, GetSuppliers, 
        AddRawMaterial, GetRawMaterials,
        AddProduct, DeleteProduct, GetProducts, 
        SaveRecipeItem, GetRecipe,
        ReceiveStockV2 
    } from '../../wailsjs/go/main/App';

    let activeView = 'products';
    let suppliers = [];
    let materials = [];
    let products = [];
    let newSupplier = { name: '', contact: '' };
    let editingSupplier = null; 
    let newMaterial = { supplierID: 0, name: '', unit: 'ml', reorder: 100 };
    let newProduct = { name: '', category: 'Coffee', price: 0 };
    let selectedProduct = null;
    let recipeList = [];
    let recipeInput = { materialID: 0, qty: 0 };
    let stockModalOpen = false;
    let stockForm = { material: null, qty: 0, cost: 0, supplierID: 0 };

    async function loadData() {
        suppliers = await GetSuppliers() || [];
        materials = await GetRawMaterials() || [];
        products = await GetProducts() || [];
        if (suppliers.length > 0 && newMaterial.supplierID === 0) newMaterial.supplierID = suppliers[0].id;
        if (materials.length > 0) recipeInput.materialID = materials[0].id;
    }
    onMount(loadData);

    async function saveSupplier() { if(!newSupplier.name) return; await AddSupplier(newSupplier.name, newSupplier.contact); newSupplier = {name:'', contact:''}; loadData(); }
    function startEditSupplier(s) { editingSupplier = { ...s }; activeView = 'suppliers'; }
    async function saveEditedSupplier() { if(!editingSupplier.name) return; await UpdateSupplier(editingSupplier.id, editingSupplier.name, editingSupplier.contact_info); editingSupplier = null; loadData(); }
    function cancelEditSupplier() { editingSupplier = null; }
    async function saveMaterial() { if(!newMaterial.name) return; await AddRawMaterial(parseInt(newMaterial.supplierID), newMaterial.name, newMaterial.unit, parseInt(newMaterial.reorder)); newMaterial.name = ''; loadData(); }
    async function saveProduct() { if(!newProduct.name) return; let cents = Math.round(parseFloat(newProduct.price) * 100); await AddProduct(newProduct.name, newProduct.category, cents); newProduct.name = ''; newProduct.price = 0; loadData(); }
    async function deleteItem(id) { if(!confirm("Permanently remove this item?")) return; await DeleteProduct(id); loadData(); }
    async function selectForRecipe(product) { selectedProduct = product; recipeList = await GetRecipe(product.id) || []; }
    async function addIngredient() { if(!selectedProduct) return; await SaveRecipeItem(selectedProduct.id, parseInt(recipeInput.materialID), parseInt(recipeInput.qty)); recipeList = await GetRecipe(selectedProduct.id); }
    function openStockModal(material) { stockForm = { material: material, qty: 0, cost: 0, supplierID: material.supplier_id || (suppliers[0]?.id) }; stockModalOpen = true; }
    async function submitStockIn() { if (stockForm.qty <= 0) return alert("Invalid Quantity"); let costCents = Math.round(parseFloat(stockForm.cost) * 100); try { await ReceiveStockV2(stockForm.material.id, parseInt(stockForm.qty), parseInt(stockForm.supplierID), costCents); stockModalOpen = false; loadData(); alert("Stock Received"); } catch (e) { alert("Error: " + e); } }
</script>

<div class="h-full flex flex-col p-6 text-slate-200 relative">
    <div class="flex justify-between items-center mb-6">
        <h2 class="text-2xl font-bold text-white">Back Office</h2>
        <div class="bg-slate-800 p-1 rounded-lg flex border border-slate-700">
            <button class="px-4 py-1 rounded-md text-sm {activeView === 'products' ? 'bg-blue-600 text-white' : 'text-slate-400'}" on:click={() => activeView = 'products'}>Menu Items</button>
            <button class="px-4 py-1 rounded-md text-sm {activeView === 'materials' ? 'bg-blue-600 text-white' : 'text-slate-400'}" on:click={() => activeView = 'materials'}>Raw Materials</button>
            <button class="px-4 py-1 rounded-md text-sm {activeView === 'suppliers' ? 'bg-blue-600 text-white' : 'text-slate-400'}" on:click={() => activeView = 'suppliers'}>Suppliers</button>
        </div>
    </div>

    <div class="flex gap-6 h-full overflow-hidden">
        <div class="w-1/3 bg-slate-800/50 border border-slate-700 rounded-xl p-5 h-fit">
            {#if activeView === 'products'}
                <h3 class="text-lg font-bold text-orange-400 mb-4">Add Menu Item</h3>
                <div class="flex flex-col gap-3">
                    <input type="text" bind:value={newProduct.name} placeholder="Item Name (e.g. Cappuccino)" class="w-full bg-slate-900 text-white p-2.5 rounded-lg border border-slate-600 focus:border-blue-500 outline-none">
                    <div class="flex gap-2">
                        <select bind:value={newProduct.category} class="w-1/2 bg-slate-900 text-white p-2.5 rounded-lg border border-slate-600 focus:border-blue-500 outline-none">
                            <option>Hot Coffee</option><option>Cold Coffee</option><option>Fresh Fruit</option><option>Milkshakes</option><option>Ice Cream</option>
                        </select>
                        <input type="number" bind:value={newProduct.price} placeholder="Price" class="w-1/2 bg-slate-900 text-white p-2.5 rounded-lg border border-slate-600 focus:border-blue-500 outline-none">
                    </div>
                    <button on:click={saveProduct} class="w-full text-white py-2.5 rounded-lg font-bold shadow-lg mt-2 bg-orange-600 hover:bg-orange-500 transition-all">Save Item</button>
                </div>
                {#if selectedProduct}
                    <div class="mt-8 border-t border-slate-700 pt-4">
                        <div class="flex justify-between items-center mb-2">
                            <span class="text-sm font-bold text-white">Recipe: {selectedProduct.name}</span>
                            <button on:click={() => selectedProduct = null} class="text-xs text-red-400">Close</button>
                        </div>
                        <div class="bg-slate-900 p-3 rounded-lg mb-3">
                            {#each recipeList as r}
                                <div class="flex justify-between text-sm border-b border-slate-800 py-1">
                                    <span>{r.material_name}</span><span class="text-orange-400">{r.qty_needed}</span>
                                </div>
                            {/each}
                            {#if recipeList.length === 0} <div class="text-xs text-slate-500">No ingredients linked yet.</div> {/if}
                        </div>
                        <div class="flex gap-2">
                            <select bind:value={recipeInput.materialID} class="w-full bg-slate-900 text-white p-2 rounded border border-slate-600 focus:border-blue-500 outline-none text-xs">
                                {#each materials as m} <option value={m.id}>{m.name} ({m.unit})</option> {/each}
                            </select>
                            <input type="number" bind:value={recipeInput.qty} placeholder="Qty" class="w-20 bg-slate-900 text-white p-2 rounded border border-slate-600 focus:border-blue-500 outline-none text-xs">
                        </div>
                        <button on:click={addIngredient} class="w-full text-white py-1.5 rounded font-bold shadow-lg mt-2 bg-blue-600 hover:bg-blue-500 text-xs transition-all">Add Ingredient</button>
                    </div>
                {/if}
            {:else if activeView === 'materials'}
                 <h3 class="text-lg font-bold text-emerald-400 mb-4">Add Raw Material</h3>
                 <input type="text" bind:value={newMaterial.name} placeholder="Material Name" class="w-full bg-slate-900 text-white p-2.5 rounded-lg border border-slate-600 focus:border-blue-500 outline-none mb-2">
                 <div class="flex gap-2 mb-2">
                    <select bind:value={newMaterial.unit} class="w-1/2 bg-slate-900 text-white p-2.5 rounded-lg border border-slate-600 focus:border-blue-500 outline-none">
                        <option value="ml">ml</option><option value="g">g</option><option value="unit">Count</option>
                    </select>
                    <input type="number" bind:value={newMaterial.reorder} placeholder="Alert Level" class="w-1/2 bg-slate-900 text-white p-2.5 rounded-lg border border-slate-600 focus:border-blue-500 outline-none">
                 </div>
                 <select bind:value={newMaterial.supplierID} class="w-full bg-slate-900 text-white p-2.5 rounded-lg border border-slate-600 focus:border-blue-500 outline-none mb-2">
                    {#each suppliers as s} <option value={s.id}>{s.name}</option> {/each}
                 </select>
                 <button on:click={saveMaterial} class="w-full text-white py-2.5 rounded-lg font-bold shadow-lg mt-2 bg-emerald-600 hover:bg-emerald-500 transition-all">Save Material</button>
            {:else}
                 {#if editingSupplier}
                    <h3 class="text-lg font-bold text-yellow-400 mb-4">Edit Supplier</h3>
                    <input type="text" bind:value={editingSupplier.name} class="w-full bg-slate-900 text-white p-2.5 rounded-lg border border-yellow-600 focus:border-yellow-500 outline-none mb-2">
                    <input type="text" bind:value={editingSupplier.contact_info} class="w-full bg-slate-900 text-white p-2.5 rounded-lg border border-yellow-600 focus:border-yellow-500 outline-none mb-2">
                    <div class="flex gap-2">
                        <button on:click={cancelEditSupplier} class="w-1/2 bg-slate-700 text-white py-2 rounded hover:bg-slate-600">Cancel</button>
                        <button on:click={saveEditedSupplier} class="w-1/2 bg-yellow-600 hover:bg-yellow-500 text-white py-2 rounded font-bold">Update</button>
                    </div>
                 {:else}
                    <h3 class="text-lg font-bold text-blue-400 mb-4">Add Supplier</h3>
                    <input type="text" bind:value={newSupplier.name} placeholder="Name" class="w-full bg-slate-900 text-white p-2.5 rounded-lg border border-slate-600 focus:border-blue-500 outline-none mb-2">
                    <input type="text" bind:value={newSupplier.contact} placeholder="Contact" class="w-full bg-slate-900 text-white p-2.5 rounded-lg border border-slate-600 focus:border-blue-500 outline-none mb-2">
                    <button on:click={saveSupplier} class="w-full text-white py-2.5 rounded-lg font-bold shadow-lg mt-2 bg-blue-600 hover:bg-blue-500 transition-all">Save Supplier</button>
                 {/if}
            {/if}
        </div>

        <div class="w-2/3 bg-slate-800/50 border border-slate-700 rounded-xl overflow-hidden flex flex-col">
            <div class="overflow-auto flex-1">
                <table class="w-full text-left">
                    <thead class="bg-slate-800 text-slate-400 text-xs uppercase font-bold">
                        <tr>
                            <th class="p-4">Name</th>
                            <th class="p-4">{activeView === 'products' ? 'Price' : (activeView === 'materials' ? 'Stock' : 'Contact')}</th>
                            <th class="p-4">Action</th>
                        </tr>
                    </thead>
                    <tbody class="divide-y divide-slate-700/50">
                        {#if activeView === 'products'}
                            {#each products as p}
                                <tr class="hover:bg-slate-700/40">
                                    <td class="p-4 font-medium">{p.name} <span class="text-xs text-slate-500 block">{p.category}</span></td>
                                    <td class="p-4">{(p.price_cents / 100).toFixed(2)}</td>
                                    <td class="p-4 flex gap-2">
                                        <button on:click={() => selectForRecipe(p)} class="text-xs bg-slate-700 hover:bg-slate-600 px-3 py-1 rounded border border-slate-500">Edit Recipe</button>
                                        <button on:click={() => deleteItem(p.id)} class="text-xs bg-red-900/50 text-red-400 border border-red-800 hover:bg-red-900 px-2 py-1 rounded transition-all">Remove</button>
                                    </td>
                                </tr>
                            {/each}
                        {:else if activeView === 'materials'}
                            {#each materials as m}
                                <tr class="hover:bg-slate-700/40">
                                    <td class="p-4">{m.name}</td>
                                    <td class="p-4">
                                        <span class="font-mono text-lg {m.current_stock < m.reorder_level ? 'text-red-400 font-bold' : 'text-emerald-400'}">{m.current_stock}</span> 
                                        <span class="text-xs text-slate-500 ml-1">{m.unit}</span>
                                    </td>
                                    <td class="p-4">
                                        <button on:click={() => openStockModal(m)} class="bg-emerald-600 hover:bg-emerald-500 text-white text-xs px-3 py-1.5 rounded font-bold shadow transition-all">+ Stock In</button>
                                    </td>
                                </tr>
                            {/each}
                        {:else}
                            {#each suppliers as s}
                                <tr class="hover:bg-slate-700/40">
                                    <td class="p-4">{s.name}</td>
                                    <td class="p-4 text-slate-400">{s.contact_info}</td>
                                    <td class="p-4">
                                        <button on:click={() => startEditSupplier(s)} class="text-xs bg-slate-700 text-yellow-500 border border-slate-600 hover:bg-slate-600 px-3 py-1 rounded transition-all">Edit</button>
                                    </td>
                                </tr>
                            {/each}
                        {/if}
                    </tbody>
                </table>
            </div>
        </div>
    </div>

    {#if stockModalOpen}
        <div class="fixed inset-0 bg-black/80 flex items-center justify-center z-50">
            <div class="bg-slate-800 p-6 rounded-xl w-96 border border-slate-600 shadow-2xl">
                <h3 class="text-xl font-bold text-emerald-400 mb-4">Stock In: {stockForm.material.name}</h3>
                
                <label class="block mb-3">
                    <span class="text-xs text-slate-400 block mb-1">Supplier</span>
                    <select bind:value={stockForm.supplierID} class="w-full bg-slate-900 text-white p-2 rounded border border-slate-700 focus:border-blue-500 outline-none">
                        {#each suppliers as s} <option value={s.id}>{s.name}</option> {/each}
                    </select>
                </label>

                <label class="block mb-3">
                    <span class="text-xs text-slate-400 block mb-1">Quantity to Add ({stockForm.material.unit})</span>
                    <input type="number" bind:value={stockForm.qty} class="w-full bg-slate-900 text-white p-2 rounded border border-slate-700 focus:border-emerald-500 outline-none">
                </label>

                <label class="block mb-6">
                    <span class="text-xs text-slate-400 block mb-1">Total Cost (LKR)</span>
                    <input type="number" bind:value={stockForm.cost} class="w-full bg-slate-900 text-white p-2 rounded border border-slate-700 focus:border-emerald-500 outline-none">
                </label>

                <div class="flex gap-2">
                    <button on:click={() => stockModalOpen = false} class="w-1/2 bg-slate-700 text-white py-2 rounded hover:bg-slate-600 transition-all">Cancel</button>
                    <button on:click={submitStockIn} class="w-1/2 bg-emerald-600 hover:bg-emerald-500 text-white py-2 rounded font-bold transition-all">Confirm</button>
                </div>
            </div>
        </div>
    {/if}
</div>