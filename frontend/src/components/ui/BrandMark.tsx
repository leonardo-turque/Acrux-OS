type BrandMarkProps = {
  compact?: boolean;
  className?: string;
};

export function BrandMark({ compact = false, className = "" }: BrandMarkProps) {
  const classes = ["brand-lockup", compact ? "brand-lockup-compact" : "", className].filter(Boolean).join(" ");

  return (
    <div className={classes} aria-label="Acrux OS">
      <img className="brand-logo" src="/acrux.png" alt="" aria-hidden="true" />
      {compact ? null : <strong>Acrux OS</strong>}
    </div>
  );
}
