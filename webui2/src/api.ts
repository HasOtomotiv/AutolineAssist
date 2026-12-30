export interface EInvoiceInfo {
    UniqueDocRef: string;
    InvoiceID: string;
    CustCompanyName: string;
    PostingDate: string;
    UniqueDocKey: string;
    WIPNumber: number;
    InvoiceTotal: number;
    ReceiverEmail: string;
}

export type ExportSource = "po" | "wip";
export type ExportFormat = "so" | "csv" | "xfr";

async function get(...segments: string[]): Promise<Response> {
    const response = await fetch("/api/" + segments.map(encodeURIComponent).join("/"));
    if (!response.ok) {
        throw new Error(`HTTP ${response.status}`);
    }
    return response;
}

/** Returns null when the document is not found (the API also answers this way on a database error). */
export async function getEInvoiceInfo(docNumber: string): Promise<EInvoiceInfo | null> {
    const body = (await (await get("einvoiceinfo", docNumber)).json()) as { data: EInvoiceInfo | null };
    return body.data;
}

export async function getPartsFile(
    source: ExportSource,
    format: ExportFormat,
    location: string,
    number: string
): Promise<Blob> {
    const endpoint = source === "po" ? "getporecords" : "getwiprecords";
    return (await get(endpoint, format, location, number)).blob();
}

export type CompareStatus =
    | "match"
    | "quantity"
    | "price"
    | "quantity_price"
    | "only_autoline"
    | "only_invoice";

export interface CompareSide {
    quantity: number;
    unitPrice: number;
    amount: number;
    lines: number;
}

/** One part; differences are invoice minus Autoline. */
export interface CompareRow {
    partNumber: string;
    invoiceCode: string;
    name: string;
    orders: number[];
    autoline: CompareSide | null;
    invoice: CompareSide | null;
    quantityDiff: number;
    priceDiff: number;
    amountDiff: number;
    status: CompareStatus;
}

export interface CompareResult {
    invoiceInfo: {
        id: string;
        uuid: string;
        date: string;
        supplier: string;
        currency: string;
        exchangeRate: number;
        despatches: string[];
        priceComparable: boolean;
    };
    rows: CompareRow[];
    counts: Partial<Record<CompareStatus, number>>;
    autoline: CompareSide;
    invoice: CompareSide;
}

/** Error with the machine-readable code sent by the API. */
export class ApiError extends Error {
    code: string;

    constructor(code: string, message: string) {
        super(message);
        this.code = code;
    }
}

export async function compareInvoice(loc: string, grn: string, ettn: string): Promise<CompareResult> {
    const response = await fetch("/api/invoicecompare?" + new URLSearchParams({ loc, grn, ettn }));
    if (!response.ok) {
        const body = (await response.json().catch(() => ({}))) as { code?: string; message?: string };
        throw new ApiError(body.code ?? "", body.message ?? `HTTP ${response.status}`);
    }
    return (await response.json()) as CompareResult;
}
