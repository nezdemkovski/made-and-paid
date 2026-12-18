export function ThemeSample({ html }: { html: string }) {
  return (
    <div className="invoice-sample" aria-hidden="true">
      <iframe title="" tabIndex={-1} sandbox="" loading="lazy" srcDoc={html} />
    </div>
  );
}
