/** 通用后台 UI 套件：页面头、卡片、表格、表单、弹窗、确认框、标签与空态。 */
import { useCallback, useMemo, useState } from "react";
import type { ButtonHTMLAttributes, ChangeEvent, HTMLAttributes, InputHTMLAttributes, ReactNode, SelectHTMLAttributes, TextareaHTMLAttributes } from "react";
import { Chip } from "@/components/base/badges/chip";
import { Button } from "@/components/base/buttons/button";
import { Modal, ModalBody, ModalFooter, ModalHeader } from "@/components/base/modal/modal";
import { Table, TableBody, TableCell, TableColumn, TableHeader, TableRow } from "@/components/base/table/table";
import { cx } from "@/utils/cx";
import type { Tone } from "../lib/labels";

/* ---------- 页面骨架 ---------- */

export function PageHeader({
  title,
  description,
  actions,
  back,
}: {
  title: ReactNode;
  description?: ReactNode;
  actions?: ReactNode;
  back?: { label: string; onClick: () => void };
}) {
  return (
    <div className="flex flex-wrap items-end justify-between gap-4">
      <div className="flex min-w-0 flex-col gap-1">
        {back ? (
          <button
            type="button"
            onClick={back.onClick}
            className="mb-1 flex w-fit items-center gap-1 text-caption-1-semibold text-text-tertiary transition-colors hover:text-text-primary"
          >
            ← {back.label}
          </button>
        ) : null}
        <h1 className="text-title-2-semibold text-text-primary">{title}</h1>
        {description ? <p className="max-w-3xl text-body-medium text-text-tertiary">{description}</p> : null}
      </div>
      {actions ? <div className="flex flex-wrap items-center gap-2">{actions}</div> : null}
    </div>
  );
}

export function Section({ className, children, ...rest }: HTMLAttributes<HTMLDivElement>) {
  return (
    <section {...rest} className={cx("rounded-3xl border border-border-button-default bg-background-primary-default p-5 shadow-xs", className)}>
      {children}
    </section>
  );
}

export function SectionHead({ title, actions, hint }: { title: ReactNode; actions?: ReactNode; hint?: ReactNode }) {
  return (
    <div className="mb-4 flex flex-wrap items-start justify-between gap-3">
      <div className="flex flex-col gap-0.5">
        <h2 className="text-body-medium font-medium text-text-primary">{title}</h2>
        {hint ? <p className="text-caption-1 text-text-tertiary">{hint}</p> : null}
      </div>
      {actions ? <div className="flex flex-wrap items-center gap-2">{actions}</div> : null}
    </div>
  );
}

export function EmptyState({ text, action }: { text: string; action?: ReactNode }) {
  return (
    <div className="flex flex-col items-center justify-center gap-3 rounded-2xl border border-dashed border-border-button-default px-6 py-12 text-center">
      <p className="text-body-medium text-text-tertiary">{text}</p>
      {action}
    </div>
  );
}

export function LoadingState({ text = "加载中…" }: { text?: string }) {
  return (
    <div className="flex items-center justify-center gap-2 py-16 text-body-medium text-text-tertiary">
      <span className="size-4 animate-spin rounded-full border-2 border-border-button-default border-t-accent-500" />
      {text}
    </div>
  );
}

export function ErrorState({ text, onRetry }: { text: string; onRetry?: () => void }) {
  return (
    <div className="flex flex-col items-center justify-center gap-3 py-16 text-center">
      <p className="max-w-md text-body-medium text-text-error-primary">{text}</p>
      {onRetry ? (
        <Button variant="secondary" size="small" onClick={onRetry}>
          重试
        </Button>
      ) : null}
    </div>
  );
}

/* ---------- 标签与灯色 ---------- */

const toneToChip: Record<Tone, "lime" | "orange" | "rose" | "neutral"> = {
  success: "lime",
  warning: "orange",
  danger: "rose",
  info: "neutral",
};

export function ToneChip({ tone, children }: { tone: Tone; children: ReactNode }) {
  return (
    <Chip color={toneToChip[tone]} variant="subtle">
      {children}
    </Chip>
  );
}

export function LightPill({ light, text }: { light: string; text?: string }) {
  const cls =
    ({
      green: "bg-notification-success-foreground",
      yellow: "bg-chart-8-active",
      red: "bg-notification-error-foreground",
      gray: "bg-foreground-icon-quaternary",
    })[light] || "bg-foreground-icon-quaternary";
  return (
    <span className="inline-flex items-center gap-1.5 whitespace-nowrap text-caption-1-semibold text-text-secondary">
      <span aria-hidden className={cx("size-2.5 rounded-full", cls)} />
      {text || ({ green: "绿灯", yellow: "黄灯", red: "红灯", gray: "灰灯" })[light] || "—"}
    </span>
  );
}

export function KpiCard({ label, value, delta, hint }: { label: string; value: ReactNode; delta?: ReactNode; hint?: ReactNode }) {
  return (
    <Section className="flex flex-col gap-1 p-4">
      <span className="text-caption-1-semibold text-text-tertiary">{label}</span>
      <span className="text-display-3-semibold tracking-tight text-text-primary tabular-nums">{value}</span>
      {delta || hint ? (
        <span className="flex items-center gap-2 text-caption-1 text-text-tertiary">
          {delta}
          {hint}
        </span>
      ) : null}
    </Section>
  );
}

/* ---------- 选项卡 ---------- */

export function Tabs<T extends string>({ tabs, value, onChange }: { tabs: { key: T; label: ReactNode; count?: number }[]; value: T; onChange: (v: T) => void }) {
  return (
    <div role="tablist" className="flex flex-wrap items-center gap-1 rounded-xl border border-border-button-default bg-background-secondary-default p-1">
      {tabs.map((tab) => {
        const active = tab.key === value;
        return (
          <button
            key={tab.key}
            type="button"
            role="tab"
            aria-selected={active}
            onClick={() => onChange(tab.key)}
            className={cx(
              "flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-caption-1-semibold transition-colors",
              active ? "bg-background-primary-default text-text-primary shadow-xs" : "text-text-tertiary hover:text-text-secondary",
            )}
          >
            {tab.label}
            {tab.count !== undefined ? <span className="rounded-full bg-background-tertiary-default px-1.5 text-caption-2-semibold tabular-nums">{tab.count}</span> : null}
          </button>
        );
      })}
    </div>
  );
}

/* ---------- 表格 ---------- */

export interface Column<T> {
  key: string;
  title: ReactNode;
  width?: number;
  align?: "start" | "end" | "center";
  render: (row: T, index: number) => ReactNode;
}

export function SimpleTable<T>({
  columns,
  rows,
  rowKey,
  empty,
  loading,
  size = "sm",
  rowClassName,
}: {
  columns: Column<T>[];
  rows: T[];
  rowKey: (row: T, index: number) => string | number;
  empty?: ReactNode;
  loading?: boolean;
  size?: "sm" | "md";
  rowClassName?: (row: T) => string;
}) {
  if (loading) return <LoadingState />;
  if (!rows.length) return <div className="py-6">{empty ?? <EmptyState text="暂无数据" />}</div>;
  return (
    <Table size={size} aria-label="数据表">
      <TableHeader>
        {columns.map((col) => (
          <TableColumn key={col.key} isRowHeader={col.key === columns[0].key} className={col.align === "end" ? "text-end" : undefined}>
            {col.title}
          </TableColumn>
        ))}
      </TableHeader>
      <TableBody>
        {rows.map((row, index) => (
          <TableRow key={rowKey(row, index)} className={rowClassName?.(row)}>
            {columns.map((col) => (
              <TableCell key={col.key} className={cx("align-middle", col.align === "end" && "text-end", col.align === "center" && "text-center")}>
                {col.render(row, index)}
              </TableCell>
            ))}
          </TableRow>
        ))}
      </TableBody>
    </Table>
  );
}

/* ---------- 表单 ---------- */

function fieldShell(label: ReactNode, hint: ReactNode, required: boolean, content: ReactNode, error?: ReactNode) {
  return (
    <label className="flex flex-col gap-1.5">
      {label ? (
        <span className="text-caption-1-semibold text-text-secondary">
          {label}
          {required ? <span className="ml-0.5 text-text-error-primary">*</span> : null}
        </span>
      ) : null}
      {content}
      {error ? <span className="text-caption-1 text-text-error-primary">{error}</span> : null}
      {hint ? <span className="text-caption-1 text-text-tertiary">{hint}</span> : null}
    </label>
  );
}

const inputBase =
  "h-9 w-full rounded-md border border-border-button-default bg-background-primary-default px-2.5 text-body-medium text-text-primary shadow-xs outline-none transition placeholder:text-text-placeholder hover:border-border-button-hover focus-visible:border-border-focus-ring focus-visible:ring-2 focus-visible:ring-border-focus-ring/60 disabled:cursor-not-allowed disabled:bg-background-secondary-default";

export function TextInput({
  label,
  hint,
  error,
  required,
  className,
  ...props
}: InputHTMLAttributes<HTMLInputElement> & { label?: ReactNode; hint?: ReactNode; error?: ReactNode }) {
  return fieldShell(
    label,
    hint,
    Boolean(required),
    <input {...props} required={required} className={cx(inputBase, className)} />,
    error,
  );
}

export function NumberInput({
  label,
  hint,
  value,
  onChange,
  className,
  ...props
}: Omit<InputHTMLAttributes<HTMLInputElement>, "value" | "onChange" | "type"> & {
  label?: ReactNode;
  hint?: ReactNode;
  value: number | string;
  onChange: (v: string) => void;
}) {
  return fieldShell(
    label,
    hint,
    false,
    <input
      {...props}
      type="number"
      value={value}
      onChange={(e: ChangeEvent<HTMLInputElement>) => onChange(e.target.value)}
      className={cx(inputBase, "tabular-nums", className)}
    />,
  );
}

export function DateInput({
  label,
  hint,
  value,
  onChange,
  className,
  ...props
}: Omit<InputHTMLAttributes<HTMLInputElement>, "value" | "onChange" | "type"> & { label?: ReactNode; hint?: ReactNode; value: string; onChange: (v: string) => void }) {
  return fieldShell(
    label,
    hint,
    false,
    <input {...props} type="date" value={value} onChange={(e) => onChange(e.target.value)} className={cx(inputBase, "tabular-nums", className)} />,
  );
}

export function TextArea({
  label,
  hint,
  error,
  className,
  ...props
}: TextareaHTMLAttributes<HTMLTextAreaElement> & { label?: ReactNode; hint?: ReactNode; error?: ReactNode }) {
  return fieldShell(
    label,
    hint,
    false,
    <textarea {...props} className={cx(inputBase, "h-auto min-h-20 py-2 leading-relaxed", className)} />,
    error,
  );
}

export function SelectBox<T extends string>({
  label,
  hint,
  value,
  onChange,
  options,
  className,
  disabled,
  required,
}: {
  label?: ReactNode;
  hint?: ReactNode;
  value: T;
  onChange: (v: T) => void;
  options: { value: T; label: ReactNode }[];
  className?: string;
  disabled?: boolean;
  required?: boolean;
}) {
  return fieldShell(
    label,
    hint,
    Boolean(required),
    <select
      value={value}
      onChange={(e) => onChange(e.target.value as T)}
      disabled={disabled}
      className={cx(inputBase, "appearance-none pr-8", className)}
      style={{ backgroundImage: "none" }}
    >
      {options.map((opt) => (
        <option key={opt.value} value={opt.value}>
          {typeof opt.label === "string" ? opt.label : opt.value}
        </option>
      ))}
    </select>,
  );
}

export function Checkbox({ label, checked, onChange, disabled }: { label: ReactNode; checked: boolean; onChange: (v: boolean) => void; disabled?: boolean }) {
  return (
    <label className="flex items-center gap-2 text-body-medium text-text-primary">
      <input
        type="checkbox"
        checked={checked}
        disabled={disabled}
        onChange={(e) => onChange(e.target.checked)}
        className="size-4 rounded border-border-button-default accent-accent-600"
      />
      {label}
    </label>
  );
}

export function FormGrid({ children, cols = 2 }: { children: ReactNode; cols?: 1 | 2 | 3 }) {
  return <div className={cx("grid gap-4", cols === 1 ? "grid-cols-1" : cols === 2 ? "grid-cols-1 sm:grid-cols-2" : "grid-cols-1 sm:grid-cols-2 lg:grid-cols-3")}>{children}</div>;
}

/* ---------- 弹窗与确认 ---------- */

export function FormModal({
  open,
  title,
  description,
  children,
  footer,
  onClose,
  size = "md",
  onSubmit,
}: {
  open: boolean;
  title: ReactNode;
  description?: ReactNode;
  children: ReactNode;
  footer?: ReactNode;
  onClose: () => void;
  size?: "sm" | "md" | "lg" | "xl";
  onSubmit?: () => void;
}) {
  return (
    <Modal isOpen={open} onOpenChange={(value) => !value && onClose()} size={size}>
      <ModalHeader title={title} description={description} />
      <ModalBody>
        <form
          id="pm-form"
          onSubmit={(e) => {
            e.preventDefault();
            onSubmit?.();
          }}
        >
          {children}
        </form>
      </ModalBody>
      <ModalFooter>
        {footer ?? (
          <>
            <Button variant="secondary" size="small" type="button" onClick={onClose}>
              取消
            </Button>
            <Button size="small" type="button" onClick={() => onSubmit?.()}>
              确定
            </Button>
          </>
        )}
      </ModalFooter>
    </Modal>
  );
}

export function useConfirm() {
  const [state, setState] = useState<{ title: string; body?: ReactNode; danger?: boolean; onOk: () => void | Promise<void> } | null>(null);
  const [busy, setBusy] = useState(false);

  const confirm = useCallback((title: string, onOk: () => void | Promise<void>, body?: ReactNode, danger = false) => {
    setState({ title, body, danger, onOk });
  }, []);

  const node = useMemo(
    () => (
      <Modal isOpen={Boolean(state)} onOpenChange={(value) => !value && !busy && setState(null)} size="sm">
        <ModalHeader title={state?.title || ""} description={state?.body} />
        <ModalFooter>
          <Button variant="secondary" size="small" onClick={() => setState(null)} disabled={busy}>
            取消
          </Button>
          <Button
            variant={state?.danger ? "danger" : "primary"}
            size="small"
            disabled={busy}
            onClick={async () => {
              setBusy(true);
              try {
                await state?.onOk();
                setState(null);
              } finally {
                setBusy(false);
              }
            }}
          >
            {busy ? "处理中…" : "确定"}
          </Button>
        </ModalFooter>
      </Modal>
    ),
    [state, busy],
  );

  return { confirm, node };
}

export function IconButton({ label, children, className, ...props }: ButtonHTMLAttributes<HTMLButtonElement> & { label: string }) {
  return (
    <button
      type="button"
      aria-label={label}
      title={label}
      {...props}
      className={cx(
        "inline-flex size-8 items-center justify-center rounded-md text-text-tertiary transition-colors hover:bg-background-secondary-hover hover:text-text-primary",
        className,
      )}
    >
      {children}
    </button>
  );
}

export type { SelectHTMLAttributes };


