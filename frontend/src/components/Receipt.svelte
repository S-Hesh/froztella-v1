<script>
    import { receiptData } from '../stores/receiptStore';
    import logo from '../assets/printer/logo.png'; // <-- 1. IMPORT LOGO
    
    let order = null;
    
    receiptData.subscribe(value => {
        order = value;
    });
</script>

<style>
    /* 1. HIDE ON SCREEN */
    #print-section {
        display: none;
    }

    /* 2. PRINT SETTINGS */
    @media print {
        /* CRITICAL: Tell browser this is a thermal roll */
        @page {
            margin: 0; /* Remove default browser margins */
            size: auto; /* Let printer driver decide size */
        }

        /* Hide the main app */
        :global(.no-print) {
            display: none !important;
        }

        /* Reset body for printing */
        :global(body) {
            margin: 0;
            padding: 0;
            background: white;
            visibility: hidden; /* Hide everything by default */
        }

        /* Show and Position Receipt */
        #print-section {
            display: block !important;
            visibility: visible !important;
            position: absolute;
            left: 0;
            top: 0;
            width: 100%; /* Fill the 80mm paper width */
            margin: 0;
            padding: 0;
            background: white;
            color: black !important;
            font-family: 'Courier New', monospace; /* Monospace aligns columns better */
        }

        /* Ensure all children are visible */
        #print-section * {
            visibility: visible !important;
        }
    }

    /* 3. RECEIPT DESIGN */
    .receipt {
        width: 72mm; /* 80mm paper - 4mm padding on sides */
        margin: 0 auto; /* Center it */
        padding: 5px 0;
        font-size: 12px;
        line-height: 1.2;
        font-weight: bold; /* Thermal printers need bold to be legible */
    }

    .center { text-align: center; }
    .right { text-align: right; }
    .divider { border-bottom: 1px dashed #000; margin: 5px 0; }
    
    .flex { 
        display: flex; 
        justify-content: space-between; 
    }

    /* Logo Sizing */
    .receipt-logo {
        width: 50%; /* Make logo smaller/fit */
        height: auto;
        margin: 0 auto 5px auto;
        display: block;
        filter: grayscale(100%) contrast(150%); /* Optimize for B&W printing */
    }
    
    /* Table Fixes */
    table { width: 100%; border-collapse: collapse; }
    td { vertical-align: top; }
</style>

{#if order}
<div id="print-section">
    <div class="receipt">
        <div class="center">
            <img src={logo} alt="Froztella Logo" class="receipt-logo" />
            <p>Anuradhapura</p>
            <p>Tel: 071-345 5335</p>
        </div>
        
        <div class="divider"></div>

        <div>
            <p>Date: {order.date}</p>
            <p>Ref: #{order.id}</p>
        </div>

        <div class="divider"></div>

        <div class="items">
            {#if order.items && order.items.length > 0}
                <table style="width: 100%;">
                    {#each order.items as item}
                    <tr>
                        <td style="padding: 2px 0;">
                            {item.product.name} <br>
                            <span style="font-size: 10px;">{item.qty} x {(item.product.price_cents/100).toFixed(2)}</span>
                        </td>
                        <td class="right" style="vertical-align: top;">
                            {((item.product.price_cents * item.qty)/100).toFixed(2)}
                        </td>
                    </tr>
                    {/each}
                </table>
            {:else}
                <p style="white-space: pre-wrap;">{order.itemsString || "Details unavailable"}</p>
            {/if}
        </div>

        <div class="divider"></div>

        <div class="flex bold" style="font-size: 16px;">
            <span>TOTAL</span>
            <span>LKR {(order.total).toFixed(2)}</span>
        </div>
        <div class="flex" style="margin-top: 5px;">
            <span>Payment</span>
            <span>CASH</span>
        </div>

        <div class="divider"></div>

        <div class="center" style="margin-top: 15px;">
            <p>Thank You!</p>
            <p style="font-size: 10px;">Software by HexA</p>
            <p style="font-size: 10px;">076-961 4305</p>
        </div>
    </div>
</div>
{/if}