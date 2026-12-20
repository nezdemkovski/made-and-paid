# MCP client approvals

Connect to `/mcp` via OAuth. Existing connections that required approval for every change
need fresh consent before they can write directly.

Ask separately before drafting, issuing or emailing an invoice. Warn the user in chat before
issuing a fiscalised invoice.

Made & Paid requires browser approval to queue a customer email, start or resume automatic
invoicing, change what it generates or change an active delivery address. Pausing or disabling
a schedule takes effect immediately.

## Handling a pending request

Send a progress token and display streamed notifications so the user can open the review link.
The call waits up to 90 seconds and resumes when the user approves.

If the client buffers notifications or stops waiting, check for `pending` and show
`approval_url`. The link alone doesn't mean the change ran. After approval, repeat the
same call with the original `request_id` and arguments within the ten-minute approval window.
Use the same retry if the response was lost. A completed request returns its stored ID.
Never retry a denial.
