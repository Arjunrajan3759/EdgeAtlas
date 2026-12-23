import { getContext } from "svelte";
export class Tray {
  products = $state<{ id: string; model: string }[]>([]);
  pending = $state<{ id: string; model: string } | null>(null);
  choose(p: { id: string; model: string }) {
    const item = { id: p.id, model: p.model };
    if (this.products.some((x) => x.id === p.id)) {
      this.products = this.products.filter((x) => x.id !== p.id);
      this.notify(p.model + " removed");
    } else if (this.products.length === 4) {
      this.pending = item;
    } else {
      this.products.push(item);
      this.notify(p.model + " added to comparison");
    }
  }
  selected = $state<number[]>([]);
  message = $state("");
  timer: ReturnType<typeof setTimeout> | undefined;
  toggle(index: number) {
    const has = this.selected.includes(index);
    if (has) this.selected = this.selected.filter((i) => i !== index);
    else if (this.selected.length < 4)
      this.selected = [...this.selected, index];
    else {
      this.notify("Remove a model to make room.");
      return;
    }
    this.notify(
      "Model " + (index + 1) + (has ? " removed" : " added to comparison"),
    );
  }
  notify(text: string) {
    clearTimeout(this.timer);
    this.message = text;
    this.timer = setTimeout(() => (this.message = ""), 2700);
  }
}
export function useTray() {
  return getContext<Tray>("tray");
}
