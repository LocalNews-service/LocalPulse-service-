import dns from "node:dns/promises";

export async function validateEmailDomain(email: string) {
    const domain = email.split("@")[1];

    try {
        const records = await dns.resolveMx(domain);
        return records.length > 0;
    } catch {
        return false;
    }
}