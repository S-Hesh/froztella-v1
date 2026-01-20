<script>
  import Inventory from './pages/Inventory.svelte';
  import POS from './pages/POS.svelte';
  import Reports from './pages/Reports.svelte';
  import Receipt from './components/Receipt.svelte'; 
  import logo from './assets/logo.png'; 

  let activeTab = 'pos'; 
  function setTab(tab) { activeTab = tab; }
  $: isDarkMode = activeTab === 'inventory' || activeTab === 'reports';
</script>

<main class="no-print h-screen w-screen flex flex-col font-sans overflow-hidden transition-colors duration-300 
  {isDarkMode ? 'bg-slate-900 text-slate-200' : 'bg-[#ffffff] text-[#7a004b]'}">
  
  <nav class="h-16 flex items-center px-6 justify-between shrink-0 shadow-md z-20 border-b transition-colors duration-300
    {isDarkMode ? 'bg-slate-800 border-slate-700' : 'bg-white border-[#ec9ec4]'}">
    
    <div class="flex items-center gap-3">
        <img src={logo} alt="Froztella Logo" class="h-10 object-contain" />
        <div>
            <div class="font-bold text-xs tracking-wide leading-none {isDarkMode ? 'text-white' : 'text-[#e65195]'}">Soft HexA</div>
            <div class="text-xs font-mono {isDarkMode ? 'text-slate-400' : 'text-[#ec9ec4] font-bold'}">POS System v1.0.0.0</div>
        </div>
    </div>
    
    <div class="flex gap-2 p-1 rounded-lg border transition-colors duration-300
      {isDarkMode ? 'bg-slate-900/50 border-slate-700' : 'bg-[#fff0f6] border-[#ec9ec4]'}">
      
      <button class="px-5 py-2 rounded-md font-bold transition-all {activeTab === 'pos' ? (isDarkMode ? 'bg-blue-600 text-white' : 'bg-[#e65195] text-white shadow-md') : (isDarkMode ? 'text-slate-400 hover:text-white hover:bg-slate-700' : 'text-[#7a004b] hover:bg-[#ec9ec4]/20')}" on:click={() => setTab('pos')}>🛒 Point of Sale</button>
      <button class="px-5 py-2 rounded-md font-bold transition-all {activeTab === 'inventory' ? (isDarkMode ? 'bg-blue-600 text-white shadow' : 'bg-[#e65195] text-white') : (isDarkMode ? 'text-slate-400 hover:text-white hover:bg-slate-700' : 'text-[#7a004b] hover:bg-[#ec9ec4]/20')}" on:click={() => setTab('inventory')}>📦 Inventory</button>
      <button class="px-5 py-2 rounded-md font-bold transition-all {activeTab === 'reports' ? (isDarkMode ? 'bg-blue-600 text-white shadow' : 'bg-[#e65195] text-white') : (isDarkMode ? 'text-slate-400 hover:text-white hover:bg-slate-700' : 'text-[#7a004b] hover:bg-[#ec9ec4]/20')}" on:click={() => setTab('reports')}>📊 Reports</button>
    </div>
  </nav>

  <div class="flex-1 overflow-auto relative">
    {#if activeTab === 'pos'} <POS />
    {:else if activeTab === 'inventory'} <Inventory />
    {:else} <Reports /> {/if}
  </div>

</main>

<Receipt />