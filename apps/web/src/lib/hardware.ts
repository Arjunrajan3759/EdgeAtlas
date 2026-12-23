import CircuitBoard from "@lucide/svelte/icons/circuit-board";
import Layers from "@lucide/svelte/icons/layers";
import Microchip from "@lucide/svelte/icons/microchip";
import MemoryStick from "@lucide/svelte/icons/memory-stick";
import Box from "@lucide/svelte/icons/box";
export const classes = [
  {
    slug: "sbc",
    name: "Single-board computers",
    icon: CircuitBoard,
    id: "b139ac7f-ac97-920b-692f-8c70f5ab8753",
    purpose: "Run a complete operating system on one board.",
  },
  {
    slug: "kit",
    name: "Developer kits",
    icon: Layers,
    id: "281dd385-dae3-d96c-ede7-6042fd7753ab",
    purpose: "Prototype with a board and supporting hardware.",
  },
  {
    slug: "module",
    name: "Systems on module",
    icon: Microchip,
    id: "36ab5517-f05a-fcae-f855-376bf5144fcc",
    purpose: "Integrate compute into a custom carrier board.",
  },
  {
    slug: "accelerator",
    name: "AI accelerators",
    icon: MemoryStick,
    id: "15115289-387e-1e34-ef7e-e8f62528587a",
    purpose: "Add inference capability to an existing host.",
  },
  {
    slug: "system",
    name: "Edge systems",
    icon: Box,
    id: "c690b69d-3df3-ebb7-9f2e-54ebb5d72d10",
    purpose: "Deploy a complete enclosed computer.",
  },
];
export function detail(index: number) {
  return `/preview/board?id=${classes[index].id}` as const;
}
