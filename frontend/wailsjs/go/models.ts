export namespace analysis {
	
	export class Effort {
	    distanceM: number;
	    timeS: number;
	    // Go type: time
	    start: any;
	
	    static createFrom(source: any = {}) {
	        return new Effort(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.distanceM = source["distanceM"];
	        this.timeS = source["timeS"];
	        this.start = this.convertValues(source["start"], null);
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
	export class Flag {
	    kind: string;
	    info: boolean;
	    occurrence: number;
	    count?: number;
	    value?: number;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new Flag(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.info = source["info"];
	        this.occurrence = source["occurrence"];
	        this.count = source["count"];
	        this.value = source["value"];
	        this.message = source["message"];
	    }
	}
	export class Occurrence {
	    stepIndex: number;
	    stepName: string;
	    intensity: string;
	    repeat: number;
	    // Go type: time
	    start: any;
	    // Go type: time
	    end: any;
	    distanceM: number;
	    elapsedS: number;
	    movingS: number;
	    avgHR: number;
	    minHR: number;
	    maxHR: number;
	    endHR: number;
	    targetLow: number;
	    targetHigh: number;
	    aboveS: number;
	    plannedS: number;
	    plannedM: number;
	
	    static createFrom(source: any = {}) {
	        return new Occurrence(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.stepIndex = source["stepIndex"];
	        this.stepName = source["stepName"];
	        this.intensity = source["intensity"];
	        this.repeat = source["repeat"];
	        this.start = this.convertValues(source["start"], null);
	        this.end = this.convertValues(source["end"], null);
	        this.distanceM = source["distanceM"];
	        this.elapsedS = source["elapsedS"];
	        this.movingS = source["movingS"];
	        this.avgHR = source["avgHR"];
	        this.minHR = source["minHR"];
	        this.maxHR = source["maxHR"];
	        this.endHR = source["endHR"];
	        this.targetLow = source["targetLow"];
	        this.targetHigh = source["targetHigh"];
	        this.aboveS = source["aboveS"];
	        this.plannedS = source["plannedS"];
	        this.plannedM = source["plannedM"];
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
	export class Split {
	    km: number;
	    distanceM: number;
	    elapsedS: number;
	    movingS: number;
	    avgHR: number;
	
	    static createFrom(source: any = {}) {
	        return new Split(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.km = source["km"];
	        this.distanceM = source["distanceM"];
	        this.elapsedS = source["elapsedS"];
	        this.movingS = source["movingS"];
	        this.avgHR = source["avgHR"];
	    }
	}

}

export namespace device {
	
	export class Result {
	    new: number;
	    duplicate: number;
	    other: number;
	    failed: number;
	    errors: string[];
	
	    static createFrom(source: any = {}) {
	        return new Result(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.new = source["new"];
	        this.duplicate = source["duplicate"];
	        this.other = source["other"];
	        this.failed = source["failed"];
	        this.errors = source["errors"];
	    }
	}
	export class Watch {
	    id: string;
	    serial: string;
	    model: string;
	    label: string;
	
	    static createFrom(source: any = {}) {
	        return new Watch(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.serial = source["serial"];
	        this.model = source["model"];
	        this.label = source["label"];
	    }
	}

}

export namespace fitx {
	
	export class Step {
	    index: number;
	    name: string;
	    intensity: string;
	    durationType: string;
	    durationValue: number;
	    repeatFrom: number;
	    repeatCount: number;
	    targetHR: boolean;
	    targetLow: number;
	    targetHigh: number;
	
	    static createFrom(source: any = {}) {
	        return new Step(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.index = source["index"];
	        this.name = source["name"];
	        this.intensity = source["intensity"];
	        this.durationType = source["durationType"];
	        this.durationValue = source["durationValue"];
	        this.repeatFrom = source["repeatFrom"];
	        this.repeatCount = source["repeatCount"];
	        this.targetHR = source["targetHR"];
	        this.targetLow = source["targetLow"];
	        this.targetHigh = source["targetHigh"];
	    }
	}
	export class Total {
	    sport: string;
	    distanceM: number;
	    timerS: number;
	    sessions: number;
	
	    static createFrom(source: any = {}) {
	        return new Total(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sport = source["sport"];
	        this.distanceM = source["distanceM"];
	        this.timerS = source["timerS"];
	        this.sessions = source["sessions"];
	    }
	}

}

export namespace main {
	
	export class Dynamics {
	    cadenceSpm: number;
	    stepLengthM: number;
	    stanceTimeMs: number;
	    vertOscCm: number;
	    vertRatio: number;
	
	    static createFrom(source: any = {}) {
	        return new Dynamics(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cadenceSpm = source["cadenceSpm"];
	        this.stepLengthM = source["stepLengthM"];
	        this.stanceTimeMs = source["stanceTimeMs"];
	        this.vertOscCm = source["vertOscCm"];
	        this.vertRatio = source["vertRatio"];
	    }
	}
	export class LapView {
	    index: number;
	    intensity: string;
	    stepIndex: number;
	    distanceM: number;
	    elapsedS: number;
	    movingS: number;
	    avgHR: number;
	    maxHR: number;
	    cadenceSpm: number;
	    avgPower: number;
	
	    static createFrom(source: any = {}) {
	        return new LapView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.index = source["index"];
	        this.intensity = source["intensity"];
	        this.stepIndex = source["stepIndex"];
	        this.distanceM = source["distanceM"];
	        this.elapsedS = source["elapsedS"];
	        this.movingS = source["movingS"];
	        this.avgHR = source["avgHR"];
	        this.maxHR = source["maxHR"];
	        this.cadenceSpm = source["cadenceSpm"];
	        this.avgPower = source["avgPower"];
	    }
	}
	export class ActivityDetail {
	    row: store.ActivityRow;
	    feel: store.Feel;
	    laps: LapView[];
	    steps: fitx.Step[];
	    occurrences: analysis.Occurrence[];
	    splits: analysis.Split[];
	    efforts: analysis.Effort[];
	    flags: analysis.Flag[];
	    dynamics: Dynamics;
	    tempC?: number;
	    plannedS: number;
	    stops: number;
	    stoppedS: number;
	    filePath: string;
	
	    static createFrom(source: any = {}) {
	        return new ActivityDetail(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.row = this.convertValues(source["row"], store.ActivityRow);
	        this.feel = this.convertValues(source["feel"], store.Feel);
	        this.laps = this.convertValues(source["laps"], LapView);
	        this.steps = this.convertValues(source["steps"], fitx.Step);
	        this.occurrences = this.convertValues(source["occurrences"], analysis.Occurrence);
	        this.splits = this.convertValues(source["splits"], analysis.Split);
	        this.efforts = this.convertValues(source["efforts"], analysis.Effort);
	        this.flags = this.convertValues(source["flags"], analysis.Flag);
	        this.dynamics = this.convertValues(source["dynamics"], Dynamics);
	        this.tempC = source["tempC"];
	        this.plannedS = source["plannedS"];
	        this.stops = source["stops"];
	        this.stoppedS = source["stoppedS"];
	        this.filePath = source["filePath"];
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
	
	export class EffPoint {
	    activityId: number;
	    date: string;
	    morning: boolean;
	    paceS: number;
	    secondsIn: number;
	
	    static createFrom(source: any = {}) {
	        return new EffPoint(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.activityId = source["activityId"];
	        this.date = source["date"];
	        this.morning = source["morning"];
	        this.paceS = source["paceS"];
	        this.secondsIn = source["secondsIn"];
	    }
	}
	
	export class PlanDay {
	    date: string;
	    name: string;
	    status: string;
	    activityId: number;
	
	    static createFrom(source: any = {}) {
	        return new PlanDay(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.name = source["name"];
	        this.status = source["status"];
	        this.activityId = source["activityId"];
	    }
	}
	export class Series {
	    t: number[];
	    pace: number[];
	    hr: number[];
	    cad: number[];
	
	    static createFrom(source: any = {}) {
	        return new Series(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.t = source["t"];
	        this.pace = source["pace"];
	        this.hr = source["hr"];
	        this.cad = source["cad"];
	    }
	}
	export class Stats {
	    totals: fitx.Total[];
	    best: store.BestEffort[];
	
	    static createFrom(source: any = {}) {
	        return new Stats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.totals = this.convertValues(source["totals"], fitx.Total);
	        this.best = this.convertValues(source["best"], store.BestEffort);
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
	export class Week {
	    start: string;
	    runs: number;
	    distanceM: number;
	    movingS: number;
	    te: number;
	    warnings: number;
	    scheduled: number;
	    completed: number;
	
	    static createFrom(source: any = {}) {
	        return new Week(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.start = source["start"];
	        this.runs = source["runs"];
	        this.distanceM = source["distanceM"];
	        this.movingS = source["movingS"];
	        this.te = source["te"];
	        this.warnings = source["warnings"];
	        this.scheduled = source["scheduled"];
	        this.completed = source["completed"];
	    }
	}

}

export namespace store {
	
	export class ActivityRow {
	    id: number;
	    deviceSerial: string;
	    fileName: string;
	    // Go type: time
	    start: any;
	    sport: string;
	    distanceM: number;
	    elapsedS: number;
	    movingS: number;
	    avgHR: number;
	    maxHR: number;
	    avgPower: number;
	    avgCadence: number;
	    teAerobic: number;
	    teAnaerobic: number;
	    workoutName: string;
	    flags: analysis.Flag[];
	    rpe: number;
	
	    static createFrom(source: any = {}) {
	        return new ActivityRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.deviceSerial = source["deviceSerial"];
	        this.fileName = source["fileName"];
	        this.start = this.convertValues(source["start"], null);
	        this.sport = source["sport"];
	        this.distanceM = source["distanceM"];
	        this.elapsedS = source["elapsedS"];
	        this.movingS = source["movingS"];
	        this.avgHR = source["avgHR"];
	        this.maxHR = source["maxHR"];
	        this.avgPower = source["avgPower"];
	        this.avgCadence = source["avgCadence"];
	        this.teAerobic = source["teAerobic"];
	        this.teAnaerobic = source["teAnaerobic"];
	        this.workoutName = source["workoutName"];
	        this.flags = this.convertValues(source["flags"], analysis.Flag);
	        this.rpe = source["rpe"];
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
	export class BestEffort {
	    distanceM: number;
	    timeS: number;
	    activityId: number;
	    // Go type: time
	    start: any;
	
	    static createFrom(source: any = {}) {
	        return new BestEffort(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.distanceM = source["distanceM"];
	        this.timeS = source["timeS"];
	        this.activityId = source["activityId"];
	        this.start = this.convertValues(source["start"], null);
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
	export class Device {
	    serial: string;
	    model: string;
	    name: string;
	    firstSeen: string;
	    lastImport: string;
	    runs: number;
	
	    static createFrom(source: any = {}) {
	        return new Device(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.serial = source["serial"];
	        this.model = source["model"];
	        this.name = source["name"];
	        this.firstSeen = source["firstSeen"];
	        this.lastImport = source["lastImport"];
	        this.runs = source["runs"];
	    }
	}
	export class Feel {
	    rpe: number;
	    feel: number;
	    note: string;
	
	    static createFrom(source: any = {}) {
	        return new Feel(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rpe = source["rpe"];
	        this.feel = source["feel"];
	        this.note = source["note"];
	    }
	}
	export class Filter {
	    serial: string;
	    from: string;
	    to: string;
	    query: string;
	    sport: string;
	
	    static createFrom(source: any = {}) {
	        return new Filter(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.serial = source["serial"];
	        this.from = source["from"];
	        this.to = source["to"];
	        this.query = source["query"];
	        this.sport = source["sport"];
	    }
	}
	export class Note {
	    id: number;
	    deviceSerial: string;
	    date: string;
	    category: string;
	    text: string;
	
	    static createFrom(source: any = {}) {
	        return new Note(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.deviceSerial = source["deviceSerial"];
	        this.date = source["date"];
	        this.category = source["category"];
	        this.text = source["text"];
	    }
	}
	export class Settings {
	    deviceSerial: string;
	    hrZones: number[];
	    effLow: number;
	    effHigh: number;
	    units: string;
	    mapEnabled: boolean;
	    theme: string;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.deviceSerial = source["deviceSerial"];
	        this.hrZones = source["hrZones"];
	        this.effLow = source["effLow"];
	        this.effHigh = source["effHigh"];
	        this.units = source["units"];
	        this.mapEnabled = source["mapEnabled"];
	        this.theme = source["theme"];
	    }
	}

}

