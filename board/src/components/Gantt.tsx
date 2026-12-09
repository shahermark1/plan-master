/** 甘特图：自绘 SVG，支持“适应 / 天 / 周 / 月”缩放、里程碑、依赖箭头与红黄绿灯。 */
import { useEffect, useMemo, useRef, useState } from "react";
import type { DepView, ItemView } from "../lib/types";
import { cx } from "@/utils/cx";

const DAY = 86_400_000;
const NAME_W = 200;
const ROW_H = 30;
const HEAD_H = 46;

type Zoom = "fit" | "day" | "week" | "month";

interface Day {
  t: number;
  label: string;
  month: string;
}

function parseDay(s: string): number {
  if (!s) return Number.NaN;
  const d = new Date(`${s}T00:00:00`);
  return d.getTime();
}

function fmtDate(t: number): string {
  const d = new Date(t);
  return `${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
}

const lightFill: Record<string, string> = {
  green: "var(--color-notification-success-foreground)",
  yellow: "var(--color-chart-8-active)",
  red: "var(--color-notification-error-foreground)",
  gray: "var(--color-foreground-icon-quaternary)",
};

export function Gantt({
  items,
  deps,
  selected,
  onSelect,
}: {
  items: ItemView[];
  deps: DepView[];
  selected?: string;
  onSelect?: (code: string) => void;
}) {
  const hostRef = useRef<HTMLDivElement | null>(null);
  const [width, setWidth] = useState(900);
  const [zoom, setZoom] = useState<Zoom>("fit");
  const [hover, setHover] = useState<{ x: number; y: number; text: string } | null>(null);

  useEffect(() => {
    const el = hostRef.current;
    if (!el) return;
    const ro = new ResizeObserver(() => setWidth(el.clientWidth));
    setWidth(el.clientWidth);
    ro.observe(el);
    return () => ro.disconnect();
  }, []);

  const model = useMemo(() => {
    const rows = items
      .map((item) => ({ item, es: parseDay(item.es || item.start_date || ""), ef: parseDay(item.ef || item.finish_date || "") }))
      .filter((row) => Number.isFinite(row.es) && Number.isFinite(row.ef));
    if (!rows.length) return null;
    const min = Math.min(...rows.map((r) => r.es));
    const max = Math.max(...rows.map((r) => r.ef));
    const totalDays = Math.max(Math.round((max - min) / DAY) + 1, 1);
    const chartW = Math.max(width - NAME_W - 16, 240);
    let dayW = 6;
    if (zoom === "fit") dayW = Math.max(chartW / totalDays, 0.4);
    else if (zoom === "day") dayW = 8;
    else if (zoom === "week") dayW = 3;
    else dayW = 1.3;
    const widthPx = Math.max(chartW, totalDays * dayW);

    const days: Day[] = [];
    for (let i = 0; i < totalDays; i += 1) {
      const t = min + i * DAY;
      const d = new Date(t);
      days.push({ t, label: fmtDate(t), month: `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}` });
    }

    const months: { label: string; x: number; w: number }[] = [];
    for (const day of days) {
      const last = months[months.length - 1];
      const x = (day.t - min) / DAY * dayW;
      if (!last || last.label !== day.month) months.push({ label: day.month, x, w: dayW });
      else last.w += dayW;
    }

    const rowMap = new Map(rows.map((r, i) => [r.item.code, { ...r, index: i }]));
    const height = HEAD_H + rows.length * ROW_H + 8;
    return { rows, rowMap, days, months, min, dayW, widthPx, height };
  }, [items, width, zoom]);

  if (!model) {
    return <p className="py-10 text-center text-caption-1 text-text-tertiary">暂无排期数据（导入或编辑节点后自动排期）。</p>;
  }

  const { rows, rowMap, days, months, min, dayW, widthPx, height } = model;
  const dayLabelStep = Math.max(1, Math.ceil(30 / Math.max(dayW, 0.1)));
  const monthLabelEvery = Math.max(1, Math.ceil(64 / (31 * Math.max(dayW, 0.1))));
  const xOf = (t: number) => (t - min) / DAY * dayW;

  return (
    <div ref={hostRef} className="relative">
      <div className="mb-2 flex items-center justify-between gap-2">
        <div className="flex items-center gap-1 rounded-lg border border-border-button-default bg-background-secondary-default p-1">
          {(["fit", "day", "week", "month"] as Zoom[]).map((z) => (
            <button
              key={z}
              type="button"
              onClick={() => setZoom(z)}
              className={cx(
                "rounded-md px-2 py-1 text-caption-1-semibold transition-colors",
                zoom === z ? "bg-background-primary-default text-text-primary shadow-xs" : "text-text-tertiary hover:text-text-secondary",
              )}
            >
              {{ fit: "适应", day: "天", week: "周", month: "月" }[z]}
            </button>
          ))}
        </div>
        <span className="text-caption-2-regular text-text-tertiary">
          {rows.length} 个节点 · {fmtDate(min)} 起 · 拖拽查看横向内容
        </span>
      </div>

      <div className="overflow-x-auto rounded-2xl border border-border-button-default">
        <svg width={NAME_W + widthPx + 16} height={height} role="img" aria-label="甘特图" className="block">
          <rect x={0} y={0} width={NAME_W} height={height} fill="var(--color-background-secondary-default)" />
          <text x={12} y={26} fontSize={12} fontWeight={600} fill="var(--color-text-secondary)">
            节点
          </text>
          {months.map((m, mi) => (
            <g key={mi}>
              {mi % monthLabelEvery === 0 ? (
                <text x={NAME_W + m.x + 4} y={18} fontSize={11} fontWeight={600} fill="var(--color-text-tertiary)">
                  {m.label}
                </text>
              ) : null}
              <line x1={NAME_W + m.x} y1={HEAD_H - 6} x2={NAME_W + m.x} y2={height} stroke="var(--color-separator-border)" strokeWidth={1} />
            </g>
          ))}
          {days.map((d, di) => {
            const wd = new Date(d.t).getDay();
            const weekend = wd === 0 || wd === 6;
            return (
              <g key={di}>
                {weekend ? <rect x={NAME_W + di * dayW} y={HEAD_H - 10} width={dayW} height={height} fill="var(--color-background-secondary-default)" opacity={0.7} /> : null}
                {dayW >= 2 && di % dayLabelStep === 0 ? (
                  <text x={NAME_W + di * dayW + 2} y={HEAD_H - 14} fontSize={9} fill="var(--color-text-quaternary)">
                    {d.label}
                  </text>
                ) : null}
              </g>
            );
          })}

          {rows.map((row, index) => {
            const y = HEAD_H + index * ROW_H;
            const { item } = row;
            const isMilestone = Boolean(item.is_milestone);
            const barX = NAME_W + xOf(row.es);
            const barW = Math.max(xOf(row.ef) + dayW - xOf(row.es), dayW);
            const progress = Math.min(Math.max(Number(item.actual_progress || 0), 0), 100);
            const active = selected === item.code;
            return (
              <g
                key={item.code}
                onClick={() => onSelect?.(item.code)}
                onMouseEnter={() => setHover({ x: 0, y, text: `${item.name} · ${item.es} ~ ${item.ef} · 实际 ${progress}%` })}
                onMouseLeave={() => setHover(null)}
                className="cursor-pointer"
              >
                <rect x={NAME_W} y={y} width={widthPx} height={ROW_H} fill={active ? "var(--color-accent-50)" : "transparent"} opacity={active ? 1 : 0.001} />
                <text x={12} y={y + ROW_H / 2 + 4} fontSize={11} fill={active ? "var(--color-accent-700)" : "var(--color-text-primary)"} fontWeight={active ? 600 : 400}>
                  {item.name.length > 14 ? `${item.name.slice(0, 14)}…` : item.name}
                </text>
                {item.critical ? <circle cx={NAME_W - 10} cy={y + ROW_H / 2} r={3} fill="var(--color-notification-error-foreground)" /> : null}
                {isMilestone ? (
                  <rect
                    x={barX + dayW / 2 - 5}
                    y={y + ROW_H / 2 - 5}
                    width={10}
                    height={10}
                    transform={`rotate(45 ${barX + dayW / 2} ${y + ROW_H / 2})`}
                    fill={lightFill[item.light || "gray"] || lightFill.gray}
                  />
                ) : (
                  <g>
                    <rect x={barX} y={y + 8} width={barW} height={14} rx={3} fill="var(--color-background-tertiary-default)" />
                    <rect x={barX} y={y + 8} width={(barW * progress) / 100} height={14} rx={3} fill="var(--color-accent-300)" />
                    <rect x={barX} y={y + 20} width={barW} height={2} fill={lightFill[item.light || "gray"] || lightFill.gray} />
                  </g>
                )}
              </g>
            );
          })}

          {deps.map((dep, index) => {
            const pred = rowMap.get(dep.pred_code);
            const succ = rowMap.get(dep.succ_code);
            if (!pred || !succ) return null;
            const x1 = NAME_W + xOf(pred.ef) + dayW;
            const y1 = HEAD_H + pred.index * ROW_H + ROW_H / 2;
            const x2 = NAME_W + xOf(succ.es);
            const y2 = HEAD_H + succ.index * ROW_H + ROW_H / 2;
            const midX = Math.max(x1 + 6, x2 - 6);
            const weak = dep.strength === "weak";
            return (
              <polyline
                key={index}
                points={`${x1},${y1} ${midX},${y1} ${midX},${y2} ${x2},${y2}`}
                fill="none"
                stroke="var(--color-foreground-icon-quaternary)"
                strokeWidth={1}
                strokeDasharray={weak ? "3 3" : undefined}
                opacity={0.8}
              />
            );
          })}
        </svg>
      </div>
      {hover ? (
        <div
          className="pointer-events-none absolute z-10 rounded-md border border-border-button-default bg-background-primary-default px-2 py-1 text-caption-2-regular text-text-secondary shadow-md"
          style={{ top: 36, insetInlineStart: Math.min(NAME_W + 8, 240) }}
        >
          {hover.text}
        </div>
      ) : null}
    </div>
  );
}
