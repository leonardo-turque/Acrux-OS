import type {
  ButtonHTMLAttributes,
  InputHTMLAttributes,
  MouseEvent,
  ReactNode,
  SelectHTMLAttributes,
  TextareaHTMLAttributes,
} from "react";
import { forwardRef, useEffect, useId, useRef, useState } from "react";
import { CheckCircle2, Circle, Eye, EyeOff, X } from "lucide-react";
import { MEMBER_EMAIL_DOMAIN, passwordRequirements } from "../../lib/validation";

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
  const generatedId = useId();
  const inputId = props.id ?? generatedId;
  const hintId = hint ? `${inputId}-hint` : undefined;
  const errorId = error ? `${inputId}-error` : undefined;
  const describedBy = [props["aria-describedby"], hintId, errorId].filter(Boolean).join(" ") || undefined;
  const field = (
    <input
      {...props}
      id={inputId}
      ref={ref}
      required={required}
      aria-invalid={error ? true : props["aria-invalid"]}
      aria-describedby={describedBy}
      className={cx("ui-input", error && "is-invalid", props.className)}
    />
  );
  if (!label) return field;
  return (
    <label className="field" htmlFor={inputId}>
      <span>
        {label} {required ? <strong aria-label="obrigatório">*</strong> : null}
      </span>
      {field}
      {hint ? <small id={hintId}>{hint}</small> : null}
      {error ? <small id={errorId} className="field-error">{error}</small> : null}
    </label>
  );
});

export const InstitutionalEmailInput = forwardRef<HTMLInputElement, Omit<InputHTMLAttributes<HTMLInputElement>, "type"> & { label?: string; hint?: string; error?: string }>(function InstitutionalEmailInput({
  label = "Email institucional",
  hint,
  error,
  required,
  ...props
}, ref) {
  const generatedId = useId();
  const inputId = props.id ?? generatedId;
  const hintId = hint ? `${inputId}-hint` : undefined;
  const errorId = error ? `${inputId}-error` : undefined;
  const describedBy = [props["aria-describedby"], hintId, errorId].filter(Boolean).join(" ") || undefined;
  return (
    <label className="field institutional-email-field" htmlFor={inputId}>
      <span>
        {label} {required ? <strong aria-label="obrigatório">*</strong> : null}
      </span>
      <div className={cx("institutional-email-control", error && "is-invalid")}>
        <input
          {...props}
          id={inputId}
          ref={ref}
          type="text"
          required={required}
          aria-invalid={error ? true : props["aria-invalid"]}
          aria-describedby={describedBy}
          autoCapitalize="none"
          autoCorrect="off"
          spellCheck={false}
          className={cx("ui-input", props.className)}
        />
        <span aria-hidden="true">@{MEMBER_EMAIL_DOMAIN}</span>
      </div>
      {hint ? <small id={hintId}>{hint}</small> : null}
      {error ? <small id={errorId} className="field-error">{error}</small> : null}
    </label>
  );
});

export const PasswordInput = forwardRef<HTMLInputElement, InputHTMLAttributes<HTMLInputElement> & { label?: string; hint?: string; error?: string }>(function PasswordInput({
  label = "Senha",
  hint,
  error,
  required,
  ...props
}, ref) {
  const [visible, setVisible] = useState(false);
  const generatedId = useId();
  const inputId = props.id ?? generatedId;
  const hintId = hint ? `${inputId}-hint` : undefined;
  const errorId = error ? `${inputId}-error` : undefined;
  const describedBy = [props["aria-describedby"], hintId, errorId].filter(Boolean).join(" ") || undefined;

  return (
    <label className="field password-field" htmlFor={inputId}>
      <span>
        {label} {required ? <strong aria-label="obrigatório">*</strong> : null}
      </span>
      <div className={cx("password-control", error && "is-invalid")}>
        <input
          {...props}
          id={inputId}
          ref={ref}
          type={visible ? "text" : "password"}
          required={required}
          aria-invalid={error ? true : props["aria-invalid"]}
          aria-describedby={describedBy}
          className={cx("ui-input", props.className)}
        />
        <button
          type="button"
          aria-label={visible ? "Ocultar senha" : "Mostrar senha"}
          onClick={() => setVisible((current) => !current)}
        >
          {visible ? <EyeOff size={18} aria-hidden="true" /> : <Eye size={18} aria-hidden="true" />}
        </button>
      </div>
      {hint ? <small id={hintId}>{hint}</small> : null}
      {error ? <small id={errorId} className="field-error">{error}</small> : null}
    </label>
  );
});

export function PasswordRequirements({ password }: { password: string }) {
  const requirements = passwordRequirements(password);
  return (
    <div className="password-requirements" aria-live="polite">
      <strong>Senha deve conter:</strong>
      <ul>
        {requirements.map((requirement) => (
          <li key={requirement.id} className={requirement.met ? "is-met" : undefined}>
            {requirement.met ? <CheckCircle2 size={16} aria-hidden="true" /> : <Circle size={16} aria-hidden="true" />}
            <span>{requirement.label}</span>
          </li>
        ))}
      </ul>
    </div>
  );
}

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
  closeOnOverlay = true,
  size = "md",
}: {
  title: string;
  description?: string;
  children: ReactNode;
  actions?: ReactNode;
  onClose: () => void;
  closeOnOverlay?: boolean;
  size?: "md" | "lg";
}) {
  const modalRef = useRef<HTMLElement | null>(null);

  useEffect(() => {
    const previousActive = document.activeElement instanceof HTMLElement ? document.activeElement : null;
    const firstFocusable = modalRef.current?.querySelector<HTMLElement>("button, [href], input, select, textarea, [tabindex]:not([tabindex='-1'])");
    firstFocusable?.focus();

    function onKeyDown(event: KeyboardEvent) {
      if (event.key === "Escape") onClose();
    }

    document.addEventListener("keydown", onKeyDown);
    document.body.classList.add("modal-open");
    return () => {
      document.removeEventListener("keydown", onKeyDown);
      document.body.classList.remove("modal-open");
      previousActive?.focus();
    };
  }, [onClose]);

  function onBackdropClick(event: MouseEvent<HTMLDivElement>) {
    if (closeOnOverlay && event.target === event.currentTarget) onClose();
  }

  return (
    <div className="modal-backdrop" role="presentation" onMouseDown={onBackdropClick}>
      <section
        className={cx("modal", size === "lg" && "modal-lg")}
        role="dialog"
        aria-modal="true"
        aria-labelledby="modal-title"
        aria-describedby={description ? "modal-description" : undefined}
        ref={modalRef}
      >
        <div className="modal-head">
          <div>
            <h2 id="modal-title">{title}</h2>
            {description ? <p id="modal-description">{description}</p> : null}
          </div>
          <button className="modal-close" type="button" aria-label="Fechar modal" onClick={onClose}><X size={18} aria-hidden="true" /></button>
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
      <Alert tone="warning">Esta ação altera dados operacionais do Acrux OS.</Alert>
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

export function StatCard({ label, value, detail, icon }: { label: string; value: ReactNode; detail?: string; icon?: ReactNode }) {
  return (
    <Card className="stat-card">
      <div>
        <span>{label}</span>
        <strong>{value}</strong>
        {detail ? <small>{detail}</small> : null}
      </div>
      {icon ? <div className="stat-card-icon">{icon}</div> : null}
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
