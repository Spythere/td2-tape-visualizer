export namespace main {
	
	export class TapePoint {
	    time: number;
	    speed: number;
	    acceleration: number;
	
	    static createFrom(source: any = {}) {
	        return new TapePoint(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.time = source["time"];
	        this.speed = source["speed"];
	        this.acceleration = source["acceleration"];
	    }
	}

}

