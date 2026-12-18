import { toast } from "@/components/ui/toast";

export const notify = (title: string, id?: string) => toast.add({ id, title, type: "success" });

export const notifyWarning = (title: string) => toast.add({ title, type: "warning" });

export const notifyError = (title: string, id?: string) => toast.add({ id, title, type: "error" });
