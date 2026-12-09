import { StatusDot } from "@/components/base/badges/status-dot";
import { cx } from "@/utils/cx";

export interface LightCounts {
  red: number;
  yellow: number;
  green: number;
  gray: number;
}

const LIGHTS = [
  { key: "green", label: "绿灯", color: "bg-chart-2" },
  { key: "yellow", label: "黄灯", color: "bg-chart-8" },
  { key: "red", label: "红灯", color: "bg-text-error-primary" },
  { key: "gray", label: "未开始", color: "bg-chart-neutral" },
] as const;

/**
 * 灯色分布：节点健康度按比例堆叠，图例给出数量与占比。
 * 颜色来自 BoardUI token（chart 系列 + 语义错误色），不写死色值。
 */
export function LightMeter({ counts }: { counts: LightCounts }) {
  const total = Math.max(counts.red + counts.yellow + counts.green + counts.gray, 1);

  return (
    <div className="flex flex-col gap-4">
      <div
        className="flex h-3 w-full overflow-hidden rounded-full bg-chart-track"
        role="img"
        aria-label={`节点灯色分布：红灯 ${counts.red}，黄灯 ${counts.yellow}，绿灯 ${counts.green}，未开始 ${counts.gray}`}
      >
        {LIGHTS.map((light) => {
          const value = counts[light.key];
          if (value <= 0) return null;
          return (
            <span
              key={light.key}
              className={cx("h-full first:rounded-s-full last:rounded-e-full", light.color)}
              style={{ width: `${(value / total) * 100}%` }}
              title={`${light.label} ${value}`}
            />
          );
        })}
      </div>

      <div className="grid grid-cols-2 gap-x-6 gap-y-2.5">
        {LIGHTS.map((light) => {
          const value = counts[light.key];
          const pct = Math.round((value / total) * 100);
          return (
            <div key={light.key} className="flex items-center justify-between gap-2">
              <span className="flex items-center gap-1.5 text-body-2-regular text-text-secondary">
                {light.key === "red" ? (
                  <span className="inline-flex size-3 shrink-0 items-center justify-center rounded-full bg-background-tertiary-error">
                    <span className="size-1.5 rounded-full bg-text-error-primary" />
                  </span>
                ) : light.key === "gray" ? (
                  <span className="inline-flex size-3 shrink-0 items-center justify-center rounded-full bg-background-secondary-default">
                    <span className="size-1.5 rounded-full bg-chart-neutral" />
                  </span>
                ) : (
                  <StatusDot color={light.key} />
                )}
                {light.label}
              </span>
              <span className="flex items-baseline justify-end gap-3 tabular-nums">
                <span className="text-body-2-medium text-text-primary">{value}</span>
                <span className="w-9 text-end text-caption-1-regular text-text-tertiary">{pct}%</span>
              </span>
            </div>
          );
        })}
      </div>
    </div>
  );
}
