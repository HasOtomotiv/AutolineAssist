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

/** BASE_URL is "base" from vite.config.ts and ends with a slash. */
const apiUrl = import.meta.env.BASE_URL + "api/";

async function get(...segments: string[]): Promise<Response> {
    const response = await fetch(apiUrl + segments.map(encodeURIComponent).join("/"));
    return checked(response);
}

/** Returns null when the document is not found. */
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
    key: string;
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

export interface InvoiceInfo {
    id: string;
    uuid: string;
    date: string;
    supplier: string;
    currency: string;
    exchangeRate: number;
    despatches: string[];
    /** False for a foreign currency invoice without a rate; its amounts are not in TRY then. */
    priceComparable: boolean;
}

export interface InvoiceLine {
    /** Simplified part code, used for grouping and matching. */
    key: string;
    sellerCode: string;
    manufacturerCode: string;
    buyerCode: string;
    name: string;
    quantity: number;
    unitPrice: number;
    amount: number;
}

export interface InvoiceLines {
    invoiceInfo: InvoiceInfo;
    lines: InvoiceLine[];
    quantity: number;
    amount: number;
}

export interface CompareResult {
    invoiceInfo: InvoiceInfo;
    rows: CompareRow[];
    counts: Partial<Record<CompareStatus, number>>;
    autoline: CompareSide;
    invoice: CompareSide;
}

/** Error with the machine-readable code and the technical detail sent by the API. */
export class ApiError extends Error {
    code: string;
    detail: string;

    constructor(code: string, message: string, detail: string) {
        super(message);
        this.code = code;
        this.detail = detail;
    }
}

export interface GoodsReceipt {
    lines: { key: string; orderNo: number; partNumber: string; quantity: number; unitPrice: number; amount: number }[];
    quantity: number;
    amount: number;
}

/** Throws an ApiError unless the request succeeded. */
async function checked(response: Response): Promise<Response> {
    if (!response.ok) {
        const body = (await response.json().catch(() => ({}))) as {
            code?: string;
            message?: string;
            detail?: string;
        };
        throw new ApiError(body.code ?? "", body.message ?? `HTTP ${response.status}`, body.detail ?? "");
    }
    return response;
}

async function query<T>(endpoint: string, params: Record<string, string>): Promise<T> {
    const response = await fetch(`${apiUrl}${endpoint}?` + new URLSearchParams(params));
    return (await (await checked(response)).json()) as T;
}

/** Lists the received parts of an Autoline goods receipt. */
export const getGoodsReceipt = (loc: string, grn: string) => query<GoodsReceipt>("goodsreceipt", { loc, grn });

/** Lists the lines of a supplier invoice; Autoline is not used. */
export const getInvoiceLines = (ettn: string) => query<InvoiceLines>("invoicelines", { ettn });

export const compareInvoice = (loc: string, grn: string, ettn: string) =>
    query<CompareResult>("invoicecompare", { loc, grn, ettn });
