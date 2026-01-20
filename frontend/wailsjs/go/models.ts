export namespace domain {
	
	export class Product {
	    id: number;
	    name: string;
	    category: string;
	    price_cents: number;
	    is_active: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Product(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.category = source["category"];
	        this.price_cents = source["price_cents"];
	        this.is_active = source["is_active"];
	    }
	}
	export class RawMaterial {
	    id: number;
	    supplier_id: number;
	    name: string;
	    unit: string;
	    current_stock: number;
	    reorder_level: number;
	
	    static createFrom(source: any = {}) {
	        return new RawMaterial(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.supplier_id = source["supplier_id"];
	        this.name = source["name"];
	        this.unit = source["unit"];
	        this.current_stock = source["current_stock"];
	        this.reorder_level = source["reorder_level"];
	    }
	}
	export class RecipeItem {
	    product_id: number;
	    raw_material_id: number;
	    material_name: string;
	    qty_needed: number;
	
	    static createFrom(source: any = {}) {
	        return new RecipeItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.product_id = source["product_id"];
	        this.raw_material_id = source["raw_material_id"];
	        this.material_name = source["material_name"];
	        this.qty_needed = source["qty_needed"];
	    }
	}
	export class Supplier {
	    id: number;
	    name: string;
	    contact_info: string;
	    // Go type: time
	    created_at: any;
	
	    static createFrom(source: any = {}) {
	        return new Supplier(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.contact_info = source["contact_info"];
	        this.created_at = this.convertValues(source["created_at"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace service {
	
	export class CheckoutItem {
	    product_id: number;
	    qty: number;
	
	    static createFrom(source: any = {}) {
	        return new CheckoutItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.product_id = source["product_id"];
	        this.qty = source["qty"];
	    }
	}
	export class ReportStockLog {
	    id: number;
	    time: string;
	    material_name: string;
	    change: number;
	    reason: string;
	    supplier_name: string;
	    cost: number;
	
	    static createFrom(source: any = {}) {
	        return new ReportStockLog(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.time = source["time"];
	        this.material_name = source["material_name"];
	        this.change = source["change"];
	        this.reason = source["reason"];
	        this.supplier_name = source["supplier_name"];
	        this.cost = source["cost"];
	    }
	}
	export class ReportTransaction {
	    id: number;
	    time: string;
	    total: number;
	    items_detail: string;
	
	    static createFrom(source: any = {}) {
	        return new ReportTransaction(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.time = source["time"];
	        this.total = source["total"];
	        this.items_detail = source["items_detail"];
	    }
	}

}

