import { glyph, icon, gold, ink, lilac, mint, paper, peach, red } from "./icon";

const sheet = (
  <>
    <path d="M4 2h10l6 6v14H4Z" fill={paper} />
    <path d="M14 2v6h6Z" fill={gold} />
  </>
);

const clock = (
  <>
    <circle cx="16.6" cy="16.5" r="5.7" fill={lilac} />
    <path d="M16.5 13.6v3.2l2.2 1.2" />
  </>
);

const plus = (
  <>
    <circle cx="16.7" cy="16.8" r="5.6" fill={gold} />
    <path d="M14 16.8h5.4m-2.7-2.7v5.4" strokeWidth={1.9} />
  </>
);

const pen = (
  <>
    <path d="M11 21l.8-4.7 7.1-8 3.2 3-7 8.2Z" fill={gold} />
    <path d="M12 16l3 3m2-8.5 3 3" />
  </>
);

export const FileIcon = icon(
  <>
    {sheet}
    <path d="M8 10h4m-4 4h7m-7 4h4" />
  </>,
);

export const FileTextIcon = icon(
  <>
    <path d="M3 4h13v17H3Z" fill={gold} />
    <path d="M7 2l14 1-1 19-14-1Z" fill={paper} />
    <path d="M10 7l7 .5m-7.3 3.4 7 .5m-7.3 3.4 4.3.3" />
  </>,
);

export const FilesIcon = icon(
  <>
    <path d="M2 6l12-3 4 16-12 3Z" fill={lilac} />
    <path d="M8 2l14 2-2.5 17L6 19Z" fill={paper} />
    <path d="M11 7l7 1m-7.5 3 6 .8m-6.5 3.1 3.2.4" />
  </>,
);

export const FileCheckIcon = icon(
  <>
    {sheet}
    <path d="M8 10h4m-4 4h3" />
    <circle cx="16.8" cy="16.7" r="5.6" fill={mint} />
    <path d="M14 16.8l1.9 1.8 3.7-4" />
  </>,
);

export const FileCheck2Icon = icon(
  <>
    {sheet}
    <path d="M7 14l1.6-1.7 2.5 2.4 4.5-4.6 1.7 1.7-6.2 6.4Z" fill={mint} />
  </>,
);

export const FileClockIcon = icon(
  <>
    {sheet}
    <path d="M8 9h3m-3 4h2" />
    {clock}
  </>,
);

export const FileCodeIcon = icon(
  <>
    {sheet}
    <path d="M9.2 11.6l-2.7 2.5 2.4 2.6m5.9-5.1 2.7 2.6-2.6 2.6m-2-6.6-1.6 8.2" />
  </>,
);

export const FileDownIcon = icon(
  <>
    {sheet}
    <path d="M10 10h4v4h3l-5 5-5-5h3Z" fill={mint} />
  </>,
);

export const FileUpIcon = icon(
  <>
    {sheet}
    <path d="M10 19h4v-5h3l-5-5-5 5h3Z" fill={peach} />
  </>,
);

export const FilePlusIcon = icon(
  <>
    {sheet}
    <path d="M8 14h8m-4-4v8" strokeWidth={2.6} />
  </>,
);

export const FilePlus2Icon = icon(
  <>
    {sheet}
    <path d="M8 9h3m-3 4h2" />
    {plus}
  </>,
);

export const FilePenIcon = icon(
  <>
    {sheet}
    {pen}
  </>,
);

export const FilePenLineIcon = icon(
  <>
    {sheet}
    <path d="M7 9h4m-4 4h2m-2 5h2" />
    {pen}
  </>,
);

export const FileSignatureIcon = icon(
  <>
    <path d="M3 2h13l3 4-1 16H3Z" fill={lilac} />
    <path d="M6 6h6M5.5 17q4-9 3.4 0l2-1" />
    <path d="M12 17l1-5 6-7 3 3-6 7Z" fill={gold} />
    <path d="M13 12l3 3m1-8 3 3" />
  </>,
);

export const CopyIcon = icon(
  <>
    <rect x="2" y="6" width="14" height="16" rx="2" fill={mint} />
    <path d="M8 2.5 21 2l.6 15-13 .7Z" fill={paper} />
    <path d="M11.5 7h6m-6 3.5h4" />
  </>,
);

export const ClipboardCheckIcon = icon(
  <>
    <rect x="4" y="4" width="16" height="18" rx="2" fill={gold} />
    <path d="M6.7 7h10.6v12H6.7Z" fill={paper} />
    <rect x="8" y="2" width="8" height="5" rx="1.5" fill={peach} />
    <path d="M9 13l2 2 4-4" strokeWidth={2} />
  </>,
);

export const NotebookPenIcon = icon(
  <>
    <path d="M4 3h14v18H4Z" fill={lilac} />
    <path d="M7 3h11v18H7Z" fill={paper} />
    <path d="M2 7h3m-3 5h3m-3 5h3m5-9h4" />
    {pen}
  </>,
);

export const BookOpenIcon = icon(
  <>
    <path d="M2 5q5-2 10 1 4-3 10-1v15q-5-2-10 1-5-3-10-1Z" fill={gold} />
    <path d="M12 6q4-3 10-1v15q-5-2-10 1Z" fill={paper} />
    <path d="M5 9h4m-4 4h3m7-4h4m-4 4h3" />
  </>,
);

export const ReceiptIcon = icon(
  <>
    <path d="M5 3h13q4 0 4 6h-8Z" fill={mint} />
    <path d="M16.5 3Q13 4 14 13l-.5 9-3-2-3 2-2.4-2L2 21.5Q4 18 3.7 8 3 3 7 3Z" fill={paper} />
    <path d="M7 8h4m-4 4h4m-4 4h2" />
  </>,
);

export const ReceiptTextIcon = icon(
  <>
    <path d="M4 2l3 2 3-2 3 2 3-2 3 2 1 18-3-2-3 2-3-2-3 2-3-2Z" fill={paper} />
    <path d="M8 8h8m-8 4h4m3 0h1" />
    <path d="M8 16h8" stroke={red} strokeWidth={2.4} />
  </>,
);

export const ArchiveIcon = icon(
  <>
    <path d="M3 7h18l-1 14H4Z" fill={gold} />
    <rect x="2" y="3" width="20" height="5" rx="1" fill={peach} />
    <rect x="8" y="11" width="8" height="4" rx="1" fill={paper} />
  </>,
);

export const ArchiveRestoreIcon = icon(
  <>
    <path d="M3 12h18l-1 9H4Z" fill={mint} />
    <path d="M2 11h5v4H2Zm15 0h5v4h-5Z" fill={paper} />
    <path d="M10 17V8H6l6-6 6 6h-4v9Z" fill={gold} />
  </>,
);

export const InboxIcon = icon(
  <>
    <path d="M2 13l4-8h12l4 8v8H2Z" fill={mint} />
    <path d="M7 2h11v14H7Z" fill={paper} />
    <path d="M10 6h5m-5 4h3" />
    <path d="M2 13h6l1.9 3h4.5l2-3H22v8H2Z" fill={mint} />
  </>,
);

export const PrinterIcon = icon(
  <>
    <path d="M6 2h12v8H6Z" fill={paper} />
    <rect x="2" y="7" width="20" height="11" rx="2" fill={lilac} />
    <path d="M6 13h12v9H6Z" fill={paper} />
    <path d="M9 17h6m-6 2.6h4" />
    <circle cx="18" cy="10.1" r="1" fill={ink} stroke="none" />
  </>,
);

export const TextIcon = icon(
  <path d="M3 4h18l-.5 5h-3l-.2-2H14l-.6 11h2.8v2.5H7.4V18h2.4l.6-11H6.5L6 9H3Z" fill={paper} />,
);

export const StampIcon = icon(
  <>
    <path d="M9 15C11 10 6 9 7 5Q8 1 12 2c6-.2 6 5 4 7q-2 2-1 6Z" fill={gold} />
    <path d="M6 13h12l3 5H3Z" fill={peach} />
    <path d="M4 21.5h16" strokeWidth={2.2} />
  </>,
);

export const PaperclipIcon = glyph(
  <path
    d="M8.2 14.5l7-7c2.4-2.5 5.2.4 2.9 2.8l-8 8c-5.3 5.1-11.2-1.2-6.1-6.2l9-9q5-4.1 8.3 1c1.6 2.6.7 5.6-1.4 7.8L10 22"
    strokeWidth={2.2}
  />,
);

export const ScissorsIcon = icon(
  <>
    <path d="M8 14 21 3q0 4-3 6L9 17ZM8 10l13 11q0-4-3-6L9 7Z" fill={paper} />
    <circle cx="5.5" cy="6.5" r="3.6" fill={peach} />
    <circle cx="5.5" cy="17.5" r="3.6" fill={gold} />
    <circle cx="12.5" cy="12" r="1" fill={ink} stroke="none" />
  </>,
);

export const SaveIcon = icon(
  <>
    <path d="M3 2.8 17 2l4 4v15H3Z" fill={mint} />
    <path d="M7 3h9v6H7Z" fill={paper} />
    <rect x="6" y="13" width="12" height="8" rx="1" fill={paper} />
    <path d="M13 5v2m-4 9h6" />
  </>,
);
