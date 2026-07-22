export namespace main {
	
	export class TapeInitData {
	    initTimeOffset: number;
	    initLines: string[];
	
	    static createFrom(source: any = {}) {
	        return new TapeInitData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.initTimeOffset = source["initTimeOffset"];
	        this.initLines = source["initLines"];
	    }
	}

}

