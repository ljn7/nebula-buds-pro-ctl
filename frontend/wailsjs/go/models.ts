export namespace model {
	
	export class GestureEvent {
	    gesture: string;
	    action: string;
	    source: string;
	    timestamp: string;
	
	    static createFrom(source: any = {}) {
	        return new GestureEvent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.gesture = source["gesture"];
	        this.action = source["action"];
	        this.source = source["source"];
	        this.timestamp = source["timestamp"];
	    }
	}
	export class LogEntry {
	    id: string;
	    direction: string;
	    hex: string;
	    summary: string;
	    timestamp: string;
	
	    static createFrom(source: any = {}) {
	        return new LogEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.direction = source["direction"];
	        this.hex = source["hex"];
	        this.summary = source["summary"];
	        this.timestamp = source["timestamp"];
	    }
	}
	export class DeviceOption {
	    name: string;
	    address: string;
	
	    static createFrom(source: any = {}) {
	        return new DeviceOption(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.address = source["address"];
	    }
	}
	export class BatteryStatus {
	    left: number;
	    right: number;
	    case: number;
	    updatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new BatteryStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.left = source["left"];
	        this.right = source["right"];
	        this.case = source["case"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class ConnectionState {
	    connected: boolean;
	    device: string;
	    address: string;
	    channel: number;
	    lastError: string;
	    updatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new ConnectionState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.connected = source["connected"];
	        this.device = source["device"];
	        this.address = source["address"];
	        this.channel = source["channel"];
	        this.lastError = source["lastError"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class AppState {
	    connection: ConnectionState;
	    battery: BatteryStatus;
	    ancMode: string;
	    debugMode: boolean;
	    autoConnect: boolean;
	    selectedDevice: string;
	    devices: DeviceOption[];
	    gestureMappings: Record<string, string>;
	    logs: LogEntry[];
	    recentGestures: GestureEvent[];
	
	    static createFrom(source: any = {}) {
	        return new AppState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.connection = this.convertValues(source["connection"], ConnectionState);
	        this.battery = this.convertValues(source["battery"], BatteryStatus);
	        this.ancMode = source["ancMode"];
	        this.debugMode = source["debugMode"];
	        this.autoConnect = source["autoConnect"];
	        this.selectedDevice = source["selectedDevice"];
	        this.devices = this.convertValues(source["devices"], DeviceOption);
	        this.gestureMappings = source["gestureMappings"];
	        this.logs = this.convertValues(source["logs"], LogEntry);
	        this.recentGestures = this.convertValues(source["recentGestures"], GestureEvent);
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

