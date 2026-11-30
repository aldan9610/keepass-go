export namespace db {
	
	export class AttachmentInfo {
	    id: number;
	    name: string;
	    size: number;
	
	    static createFrom(source: any = {}) {
	        return new AttachmentInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.size = source["size"];
	    }
	}
	export class AutoTypeAssoc {
	    window: string;
	    sequence: string;
	
	    static createFrom(source: any = {}) {
	        return new AutoTypeAssoc(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.window = source["window"];
	        this.sequence = source["sequence"];
	    }
	}
	export class CSVMapping {
	    group: number;
	    title: number;
	    username: number;
	    password: number;
	    url: number;
	    notes: number;
	    totp: number;
	    icon: number;
	
	    static createFrom(source: any = {}) {
	        return new CSVMapping(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.group = source["group"];
	        this.title = source["title"];
	        this.username = source["username"];
	        this.password = source["password"];
	        this.url = source["url"];
	        this.notes = source["notes"];
	        this.totp = source["totp"];
	        this.icon = source["icon"];
	    }
	}
	export class CustomIcon {
	    uuid: string;
	    data: string;
	    name?: string;
	
	    static createFrom(source: any = {}) {
	        return new CustomIcon(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.uuid = source["uuid"];
	        this.data = source["data"];
	        this.name = source["name"];
	    }
	}
	export class DBInfo {
	    id: string;
	    fileName: string;
	    path: string;
	    version: string;
	    name: string;
	    description: string;
	    dirty: boolean;
	    recycleBinEnabled: boolean;
	
	    static createFrom(source: any = {}) {
	        return new DBInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.fileName = source["fileName"];
	        this.path = source["path"];
	        this.version = source["version"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.dirty = source["dirty"];
	        this.recycleBinEnabled = source["recycleBinEnabled"];
	    }
	}
	export class DatabaseSettingsInput {
	    name: string;
	    description: string;
	    recycleBinEnabled: boolean;
	    historyMaxItems: number;
	    historyMaxSize: number;
	
	    static createFrom(source: any = {}) {
	        return new DatabaseSettingsInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.description = source["description"];
	        this.recycleBinEnabled = source["recycleBinEnabled"];
	        this.historyMaxItems = source["historyMaxItems"];
	        this.historyMaxSize = source["historyMaxSize"];
	    }
	}
	export class EntryAttribute {
	    key: string;
	    value: string;
	    protected: boolean;
	
	    static createFrom(source: any = {}) {
	        return new EntryAttribute(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.value = source["value"];
	        this.protected = source["protected"];
	    }
	}
	export class EntryDetail {
	    id: string;
	    groupId: string;
	    groupPath: string;
	    title: string;
	    username: string;
	    password: string;
	    url: string;
	    notes: string;
	    tags: string[];
	    iconId: number;
	    customIconUuid?: string;
	    fgColor?: string;
	    bgColor?: string;
	    expires: boolean;
	    expiryTime?: string;
	    expired: boolean;
	    created: string;
	    modified: string;
	    accessed: string;
	    usageCount: number;
	    hasAttachments: boolean;
	    hasTotp: boolean;
	    autoTypeEnabled: boolean;
	    autoTypeSequence: string;
	    attributes: EntryAttribute[];
	    attachments: AttachmentInfo[];
	    autoTypeAssociations: AutoTypeAssoc[];
	    historyCount: number;
	    overrideUrl: string;
	    excludeFromReports: boolean;
	
	    static createFrom(source: any = {}) {
	        return new EntryDetail(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.groupId = source["groupId"];
	        this.groupPath = source["groupPath"];
	        this.title = source["title"];
	        this.username = source["username"];
	        this.password = source["password"];
	        this.url = source["url"];
	        this.notes = source["notes"];
	        this.tags = source["tags"];
	        this.iconId = source["iconId"];
	        this.customIconUuid = source["customIconUuid"];
	        this.fgColor = source["fgColor"];
	        this.bgColor = source["bgColor"];
	        this.expires = source["expires"];
	        this.expiryTime = source["expiryTime"];
	        this.expired = source["expired"];
	        this.created = source["created"];
	        this.modified = source["modified"];
	        this.accessed = source["accessed"];
	        this.usageCount = source["usageCount"];
	        this.hasAttachments = source["hasAttachments"];
	        this.hasTotp = source["hasTotp"];
	        this.autoTypeEnabled = source["autoTypeEnabled"];
	        this.autoTypeSequence = source["autoTypeSequence"];
	        this.attributes = this.convertValues(source["attributes"], EntryAttribute);
	        this.attachments = this.convertValues(source["attachments"], AttachmentInfo);
	        this.autoTypeAssociations = this.convertValues(source["autoTypeAssociations"], AutoTypeAssoc);
	        this.historyCount = source["historyCount"];
	        this.overrideUrl = source["overrideUrl"];
	        this.excludeFromReports = source["excludeFromReports"];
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
	export class EntryInput {
	    title: string;
	    username: string;
	    password: string;
	    url: string;
	    notes: string;
	    tags: string[];
	    iconId: number;
	    customIconUuid: string;
	    fgColor: string;
	    bgColor: string;
	    expires: boolean;
	    expiryTime: string;
	    autoTypeEnabled: boolean;
	    autoTypeSequence: string;
	    autoTypeAssociations: AutoTypeAssoc[];
	    attributes: EntryAttribute[];
	    overrideUrl: string;
	    excludeFromReports: boolean;
	
	    static createFrom(source: any = {}) {
	        return new EntryInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.username = source["username"];
	        this.password = source["password"];
	        this.url = source["url"];
	        this.notes = source["notes"];
	        this.tags = source["tags"];
	        this.iconId = source["iconId"];
	        this.customIconUuid = source["customIconUuid"];
	        this.fgColor = source["fgColor"];
	        this.bgColor = source["bgColor"];
	        this.expires = source["expires"];
	        this.expiryTime = source["expiryTime"];
	        this.autoTypeEnabled = source["autoTypeEnabled"];
	        this.autoTypeSequence = source["autoTypeSequence"];
	        this.autoTypeAssociations = this.convertValues(source["autoTypeAssociations"], AutoTypeAssoc);
	        this.attributes = this.convertValues(source["attributes"], EntryAttribute);
	        this.overrideUrl = source["overrideUrl"];
	        this.excludeFromReports = source["excludeFromReports"];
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
	export class EntryRow {
	    id: string;
	    groupId: string;
	    groupPath: string;
	    title: string;
	    username: string;
	    password: string;
	    url: string;
	    notes: string;
	    tags: string[];
	    iconId: number;
	    customIconUuid?: string;
	    fgColor?: string;
	    bgColor?: string;
	    expires: boolean;
	    expiryTime?: string;
	    expired: boolean;
	    created: string;
	    modified: string;
	    accessed: string;
	    usageCount: number;
	    hasAttachments: boolean;
	    hasTotp: boolean;
	    autoTypeEnabled: boolean;
	    autoTypeSequence: string;
	
	    static createFrom(source: any = {}) {
	        return new EntryRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.groupId = source["groupId"];
	        this.groupPath = source["groupPath"];
	        this.title = source["title"];
	        this.username = source["username"];
	        this.password = source["password"];
	        this.url = source["url"];
	        this.notes = source["notes"];
	        this.tags = source["tags"];
	        this.iconId = source["iconId"];
	        this.customIconUuid = source["customIconUuid"];
	        this.fgColor = source["fgColor"];
	        this.bgColor = source["bgColor"];
	        this.expires = source["expires"];
	        this.expiryTime = source["expiryTime"];
	        this.expired = source["expired"];
	        this.created = source["created"];
	        this.modified = source["modified"];
	        this.accessed = source["accessed"];
	        this.usageCount = source["usageCount"];
	        this.hasAttachments = source["hasAttachments"];
	        this.hasTotp = source["hasTotp"];
	        this.autoTypeEnabled = source["autoTypeEnabled"];
	        this.autoTypeSequence = source["autoTypeSequence"];
	    }
	}
	export class GeneratorConfig {
	    length: number;
	    upper: boolean;
	    lower: boolean;
	    numbers: boolean;
	    braces: boolean;
	    punctuation: boolean;
	    quotes: boolean;
	    dashes: boolean;
	    math: boolean;
	    logograms: boolean;
	    extendedAscii: boolean;
	    excludeChars: string;
	    extraChars: string;
	    excludeLookAlike: boolean;
	    everyGroup: boolean;
	    hex: boolean;
	    mode: string;
	    wordCount: number;
	    separator: string;
	    wordCase: string;
	
	    static createFrom(source: any = {}) {
	        return new GeneratorConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.length = source["length"];
	        this.upper = source["upper"];
	        this.lower = source["lower"];
	        this.numbers = source["numbers"];
	        this.braces = source["braces"];
	        this.punctuation = source["punctuation"];
	        this.quotes = source["quotes"];
	        this.dashes = source["dashes"];
	        this.math = source["math"];
	        this.logograms = source["logograms"];
	        this.extendedAscii = source["extendedAscii"];
	        this.excludeChars = source["excludeChars"];
	        this.extraChars = source["extraChars"];
	        this.excludeLookAlike = source["excludeLookAlike"];
	        this.everyGroup = source["everyGroup"];
	        this.hex = source["hex"];
	        this.mode = source["mode"];
	        this.wordCount = source["wordCount"];
	        this.separator = source["separator"];
	        this.wordCase = source["wordCase"];
	    }
	}
	export class GroupInput {
	    name: string;
	    notes: string;
	    iconId: number;
	    customIconUuid: string;
	    expires: boolean;
	    expiryTime: string;
	    autoType: string;
	    searching: string;
	    defaultAutoTypeSequence: string;
	
	    static createFrom(source: any = {}) {
	        return new GroupInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.notes = source["notes"];
	        this.iconId = source["iconId"];
	        this.customIconUuid = source["customIconUuid"];
	        this.expires = source["expires"];
	        this.expiryTime = source["expiryTime"];
	        this.autoType = source["autoType"];
	        this.searching = source["searching"];
	        this.defaultAutoTypeSequence = source["defaultAutoTypeSequence"];
	    }
	}
	export class GroupNode {
	    id: string;
	    name: string;
	    notes: string;
	    iconId: number;
	    customIconUuid?: string;
	    expanded: boolean;
	    entries: number;
	    allEntries: number;
	    isRecycleBin: boolean;
	    children?: GroupNode[];
	
	    static createFrom(source: any = {}) {
	        return new GroupNode(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.notes = source["notes"];
	        this.iconId = source["iconId"];
	        this.customIconUuid = source["customIconUuid"];
	        this.expanded = source["expanded"];
	        this.entries = source["entries"];
	        this.allEntries = source["allEntries"];
	        this.isRecycleBin = source["isRecycleBin"];
	        this.children = this.convertValues(source["children"], GroupNode);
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
	export class HistoryItem {
	    index: number;
	    title: string;
	    username: string;
	    password: string;
	    url: string;
	    notes: string;
	    modified: string;
	
	    static createFrom(source: any = {}) {
	        return new HistoryItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.index = source["index"];
	        this.title = source["title"];
	        this.username = source["username"];
	        this.password = source["password"];
	        this.url = source["url"];
	        this.notes = source["notes"];
	        this.modified = source["modified"];
	    }
	}
	export class TotpConfig {
	    secret: string;
	    issuer: string;
	    algorithm: string;
	    digits: number;
	    period: number;
	    encoder: string;
	
	    static createFrom(source: any = {}) {
	        return new TotpConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.secret = source["secret"];
	        this.issuer = source["issuer"];
	        this.algorithm = source["algorithm"];
	        this.digits = source["digits"];
	        this.period = source["period"];
	        this.encoder = source["encoder"];
	    }
	}

}

export namespace main {
	
	export class CSVHeaderResult {
	    ok: boolean;
	    error?: string;
	    header?: string[];
	    mapping: db.CSVMapping;
	
	    static createFrom(source: any = {}) {
	        return new CSVHeaderResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.error = source["error"];
	        this.header = source["header"];
	        this.mapping = this.convertValues(source["mapping"], db.CSVMapping);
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
	export class CreateDatabaseResult {
	    ok: boolean;
	    error?: string;
	    session?: string;
	    info?: db.DBInfo;
	    tree?: db.GroupNode;
	
	    static createFrom(source: any = {}) {
	        return new CreateDatabaseResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.error = source["error"];
	        this.session = source["session"];
	        this.info = this.convertValues(source["info"], db.DBInfo);
	        this.tree = this.convertValues(source["tree"], db.GroupNode);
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
	export class GeneratorResult {
	    value: string;
	    entropy: number;
	    strength: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new GeneratorResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.value = source["value"];
	        this.entropy = source["entropy"];
	        this.strength = source["strength"];
	        this.error = source["error"];
	    }
	}
	export class OpenDatabaseResult {
	    ok: boolean;
	    error?: string;
	    session?: string;
	    info?: db.DBInfo;
	    tree?: db.GroupNode;
	
	    static createFrom(source: any = {}) {
	        return new OpenDatabaseResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.error = source["error"];
	        this.session = source["session"];
	        this.info = this.convertValues(source["info"], db.DBInfo);
	        this.tree = this.convertValues(source["tree"], db.GroupNode);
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
	export class Settings {
	    language: string;
	    hidePasswords: boolean;
	    clipClearSeconds: number;
	    lockOnIdle: boolean;
	    lockIdleSeconds: number;
	    autoSaveOnExit: boolean;
	    autoSaveOnLock: boolean;
	    showGroupPanel: boolean;
	    showPreviewPanel: boolean;
	    rememberLastFile: boolean;
	    lastFile: string;
	    theme: string;
	    confirmDelete: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.language = source["language"];
	        this.hidePasswords = source["hidePasswords"];
	        this.clipClearSeconds = source["clipClearSeconds"];
	        this.lockOnIdle = source["lockOnIdle"];
	        this.lockIdleSeconds = source["lockIdleSeconds"];
	        this.autoSaveOnExit = source["autoSaveOnExit"];
	        this.autoSaveOnLock = source["autoSaveOnLock"];
	        this.showGroupPanel = source["showGroupPanel"];
	        this.showPreviewPanel = source["showPreviewPanel"];
	        this.rememberLastFile = source["rememberLastFile"];
	        this.lastFile = source["lastFile"];
	        this.theme = source["theme"];
	        this.confirmDelete = source["confirmDelete"];
	    }
	}
	export class TotpResult {
	    code: string;
	    seconds: number;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new TotpResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.code = source["code"];
	        this.seconds = source["seconds"];
	        this.error = source["error"];
	    }
	}

}

