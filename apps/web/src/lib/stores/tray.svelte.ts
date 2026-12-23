import { getContext } from "svelte";
export class Tray {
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
