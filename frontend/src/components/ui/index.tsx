import type {
  ButtonHTMLAttributes,
  InputHTMLAttributes,
  ReactNode,
  SelectHTMLAttributes,
  TextareaHTMLAttributes,
} from "react";
import { forwardRef } from "react";

type Tone = "neutral" | "success" | "warning" | "danger" | "info";
type ButtonVariant = "primary" | "secondary" | "ghost" | "danger" | "outline";
type ButtonSize = "sm" | "md" | "lg";

function cx(...values: Array<string | false | null | undefined>) {
  return values.filter(Boolean).join(" ");
}

export function Button({
  children,
  variant = "primary",
  size = "md",
  loading = false,
  ...props
}: ButtonHTMLAttributes<HTMLButtonElement> & { variant?: ButtonVariant; size?: ButtonSize; loading?: boolean }) {
  return (
    <button
      {...props}
      disabled={props.disabled || loading}
      className={cx("ui-button", `ui-button-${variant}`, `ui-button-${size}`, props.className)}
    >
      {loading ? <Spinner size="sm" /> : null}
      <span>{children}</span>
    </button>
  );
}

export const Input = forwardRef<HTMLInputElement, InputHTMLAttributes<HTMLInputElement> & { label?: string; hint?: string; error?: string }>(function Input({
  label,
  hint,
  error,
  required,
  ...props
}, ref) {
  const field = <input {...props} ref={ref} required={required} className={cx("ui-input", error && "is-invalid", props.className)} />;
  if (!label) return field;
  return (
    <label className="field">
      <span>
        {label} {required ? <strong aria-label="obrigatório">*</strong> : null}
      </span>
      {field}
      {hint ? <small>{hint}</small> : null}
      {error ? <small className="field-error">{error}</small> : null}
    </label>
  );
});

export const Textarea = forwardRef<HTMLTextAreaElement, TextareaHTMLAttributes<HTMLTextAreaElement> & { label?: string; error?: string; counter?: boolean }>(function Textarea({
  label,
  error,
  counter,
  ...props
}, ref) {
  const valueLength = String(props.value ?? "").length;
  return (
    <label className="field">
      {label ? <span>{label}</span> : null}
      <textarea {...props} ref={ref} className={cx("ui-input", "textarea", error && "is-invalid", props.className)} />
      {counter ? <small>{valueLength} caracteres</small> : null}
      {error ? <small className="field-error">{error}</small> : null}
    </label>
  );
});

export const Select = forwardRef<HTMLSelectElement, SelectHTMLAttributes<HTMLSelectElement> & { label?: string; error?: string }>(function Select({
  label,
  error,
  children,
  ...props
}, ref) {
  const field = (
    <select {...props} ref={ref} className={cx("ui-input", error && "is-invalid", props.className)}>
      {children}
    </select>
  );
  if (!label) return field;
  return (
    <label className="field">
      <span>{label}</span>
      {field}
      {error ? <small className="field-error">{error}</small> : null}
    </label>
  );
});

export function Card({ children, className = "" }: { children: ReactNode; className?: string }) {
  return <section className={cx("ui-card", className)}>{children}</section>;
}

export function Badge({ children, tone = "neutral" }: { children: ReactNode; tone?: Tone }) {
  return <span className={cx("ui-badge", `ui-badge-${tone}`)}>{children}</span>;
}

export function Alert({ children, tone = "info" }: { children: ReactNode; tone?: Tone }) {
  return <div className={cx("ui-alert", `ui-alert-${tone}`)}>{children}</div>;
}

export function Spinner({ size = "md" }: { size?: "sm" | "md" | "lg" }) {
  return <span className={cx("ui-spinner", `ui-spinner-${size}`)} aria-label="Carregando" />;
}

export function Skeleton({ lines = 3 }: { lines?: number }) {
  return (
    <div className="skeleton-stack" aria-hidden="true">
      {Array.from({ length: lines }).map((_, index) => <span className="skeleton-line" key={index} />)}
    </div>
  );
}

export function EmptyState({ title, text, action }: { title: string; text: string; action?: ReactNode; icon?: ReactNode }) {
  return (
    <div className="empty-state">
      <strong>{title}</strong>
      <p>{text}</p>
      {action}
    </div>
  );
}

export function PageHeader({ eyebrow, title, subtitle, action }: { eyebrow?: string; title: string; subtitle?: string; action?: ReactNode }) {
  return (
    <header className="page-header">
      <div>
        {eyebrow ? <p className="eyebrow">{eyebrow}</p> : null}
        <h1>{title}</h1>
        {subtitle ? <p>{subtitle}</p> : null}
      </div>
      {action ? <div className="page-actions">{action}</div> : null}
    </header>
  );
}

export function Modal({
  title,
  description,
  children,
  actions,
  onClose,
}: {
  title: string;
  description?: string;
  children: ReactNode;
  actions?: ReactNode;
  onClose: () => void;
}) {
  return (
    <div className="modal-backdrop" role="dialog" aria-modal="true" aria-label={title}>
      <section className="modal">
        <div className="modal-head">
          <div>
            <h2>{title}</h2>
            {description ? <p>{description}</p> : null}
          </div>
          <Button variant="ghost" size="sm" onClick={onClose}>Fechar</Button>
        </div>
        <div className="modal-body">{children}</div>
        {actions ? <footer className="modal-actions">{actions}</footer> : null}
      </section>
    </div>
  );
}

export function ConfirmDialog({
  title,
  description,
  confirmLabel = "Confirmar",
  onConfirm,
  onClose,
}: {
  title: string;
  description: string;
  confirmLabel?: string;
  onConfirm: () => void;
  onClose: () => void;
}) {
  return (
    <Modal title={title} description={description} onClose={onClose} actions={<><Button variant="outline" onClick={onClose}>Cancelar</Button><Button variant="danger" onClick={onConfirm}>{confirmLabel}</Button></>}>
      <Alert tone="warning">Esta ação altera dados operacionais do Sirius OS.</Alert>
    </Modal>
  );
}

export function Table({ children }: { children: ReactNode }) {
  return <div className="table-list" role="table">{children}</div>;
}

export function ResponsiveTable({ children }: { children: ReactNode }) {
  return <div className="responsive-table">{children}</div>;
}

export function Tabs({ children }: { children: ReactNode }) {
  return <div className="tabs" role="tablist">{children}</div>;
}

export function StatCard({ label, value, detail }: { label: string; value: ReactNode; detail?: string; icon?: ReactNode }) {
  return (
    <Card className="stat-card">
      <div>
        <span>{label}</span>
        <strong>{value}</strong>
        {detail ? <small>{detail}</small> : null}
      </div>
    </Card>
  );
}

export function ChartCard({ title, children, action }: { title: string; children: ReactNode; action?: ReactNode }) {
  return (
    <Card className="chart-card">
      <header>
        <h3>{title}</h3>
        {action}
      </header>
      {children}
    </Card>
  );
}

export function Shell({ children }: { children: ReactNode }) {
  return <div className="app-content">{children}</div>;
}
