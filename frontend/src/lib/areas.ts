export const officialAreas = [
  { slug: "programacao", name: "Programação" },
  { slug: "projetos", name: "Projetos" },
  { slug: "engenharia", name: "Engenharia" },
  { slug: "gestao", name: "Gestão" },
  { slug: "social_media", name: "Social Media" },
  { slug: "prototipagem_3d", name: "Prototipagem 3D" },
] as const;

const areaMap: Map<string, string> = new Map(officialAreas.map((area) => [area.slug, area.name]));

export function areaLabel(slugOrName?: string | null) {
  if (!slugOrName) return "Sem área";
  return areaMap.get(slugOrName) ?? slugOrName;
}
