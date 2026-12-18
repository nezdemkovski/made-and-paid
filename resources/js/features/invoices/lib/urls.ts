export const invoicePdfUrl = (id: number, download = false) =>
  `/invoices/${id}/pdf${download ? "?download=1" : ""}`;

export const webInvoicePath = (i: { token: string }) => `/public/invoices/${i.token}`;
