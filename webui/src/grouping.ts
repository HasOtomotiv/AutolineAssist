export interface Groupable {
    key: string;
    quantity: number;
    unitPrice: number;
    amount: number;
}

export type Grouped<T> = T & { items: T[] };

/**
 * Adds up the lines with the same key; the unit price becomes the weighted
 * average. The other fields come from the first line. Lines without a key stay
 * separate, as in the comparison on the server.
 */
export function groupLines<T extends Groupable>(lines: T[]): Grouped<T>[] {
    const groups = new Map<string | T, Grouped<T>>();
    for (const line of lines) {
        const group = groups.get(line.key);
        if (!group || !line.key) {
            groups.set(line.key || line, { ...line, items: [line] });
            continue;
        }
        group.items.push(line);
        group.quantity += line.quantity;
        group.amount += line.amount;
        group.unitPrice = group.quantity ? group.amount / group.quantity : 0;
    }
    return [...groups.values()];
}

export const viewOptions = [
    { label: "Gruplu", value: true },
    { label: "Satırlar", value: false },
];
