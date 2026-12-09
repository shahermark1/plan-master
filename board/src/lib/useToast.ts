import { toast } from "@/components/base/toast/toast";

/** 简洁的 toast 便捷方法：useToast()(消息, 状态)。 */
export function useToast() {
  return (message: string, status: "success" | "error" | "information" | "neutral" = "information", description?: string) =>
    toast(message, { status, description });
}
