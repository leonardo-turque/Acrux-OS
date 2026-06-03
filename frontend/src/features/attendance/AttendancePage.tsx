import { FormEvent, useEffect, useMemo, useState } from "react";
import { FacialVerificationModal } from "../../components/facial/FacialVerificationModal";
import { Alert, Button, Card, EmptyState, Input, Modal, PageHeader, Select, StatCard, Textarea } from "../../components/ui";
import { DashboardLayout } from "../../layouts/DashboardLayout";
import { Area, AttendanceAttachmentInput, attendanceMe, createAttendanceAdjustment, finishAttendance, listAreas, startAttendance, WorkSession } from "../../lib/api";
import { areaLabel } from "../../lib/areas";
import { statusLabel } from "../../lib/status";

const val = (item: unknown, ...keys: string[]) => keys.map((key) => (item as Record<string, unknown>)?.[key]).find((value) => value !== undefined && value !== null) as string | undefined;
const maxAttachments = 10;
const maxAttachmentSize = 2 * 1024 * 1024;
const allowedTypes = ["application/pdf"];

function areaID(area: Area) { return area.ID ?? area.id ?? ""; }
function areaText(area: Area) { return areaLabel(area.Slug ?? area.slug ?? area.Name ?? area.name ?? "Área"); }
function formatDateTime(value?: string | null) {
  if (!value) return "Em aberto";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "-";
  return date.toLocaleString("pt-BR", { day: "2-digit", month: "2-digit", year: "numeric", hour: "2-digit", minute: "2-digit" });
}
function toDateTimeLocal(value?: string | null) {
  if (!value) return "";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "";
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`;
}
function durationLabel(hours?: number) {
  const value = Number(hours ?? 0);
  if (!Number.isFinite(value) || value <= 0) return "0h";
  const totalMinutes = Math.round(value * 60);
  return `${Math.floor(totalMinutes / 60)}h ${String(totalMinutes % 60).padStart(2, "0")}min`;
}
async function fileToAttachment(file: File): Promise<AttendanceAttachmentInput> {
  const dataUrl = await new Promise<string>((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => resolve(String(reader.result));
    reader.onerror = () => reject(reader.error);
    reader.readAsDataURL(file);
  });
  return { file_name: file.name, mime_type: file.type, size: file.size, data_base64: dataUrl.split(",")[1] ?? "" };
}

export function AttendancePage() {
  const [areas, setAreas] = useState<Area[]>([]);
  const [items, setItems] = useState<WorkSession[]>([]);
  const [current, setCurrent] = useState<WorkSession | undefined>();
  const [selectedArea, setSelectedArea] = useState("");
  const [report, setReport] = useState("");
  const [linksText, setLinksText] = useState("");
  const [attachments, setAttachments] = useState<AttendanceAttachmentInput[]>([]);
  const [selected, setSelected] = useState<WorkSession | null>(null);
  const [adjustTarget, setAdjustTarget] = useState<WorkSession | null>(null);
  const [adjustStart, setAdjustStart] = useState("");
  const [adjustEnd, setAdjustEnd] = useState("");
  const [adjustReason, setAdjustReason] = useState("");
  const [adjustError, setAdjustError] = useState<string | null>(null);
  const [adjustSubmitting, setAdjustSubmitting] = useState(false);
  const [mode, setMode] = useState<"start" | "finish" | null>(null);
  const [message, setMessage] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  async function load() {
    const [attendanceData, areaData] = await Promise.all([attendanceMe(), listAreas()]);
    setItems(attendanceData.items ?? []);
    setCurrent(attendanceData.current && val(attendanceData.current, "id", "ID") ? attendanceData.current : undefined);
    setAreas(areaData.items ?? []);
    if (!selectedArea && areaData.items?.[0]) setSelectedArea(areaID(areaData.items[0]));
  }

  useEffect(() => { load().catch((err) => setError(err instanceof Error ? err.message : "Falha ao carregar ponto")); }, []);

  const openItems = items.filter((item) => val(item, "status", "Status") === "open").length;
  const finishedHours = useMemo(() => items.reduce((sum, item) => sum + Number(item.duration_hours ?? 0), 0), [items]);

  async function start(imageBase64: string) {
    await startAttendance({ image_base64: imageBase64 });
    setMessage("Jornada iniciada com validação facial.");
    setMode(null);
    await load();
  }

  async function finish(imageBase64: string) {
    if (!selectedArea) throw new Error("Selecione a área trabalhada.");
    const links = linksText.split(/\n|,/).map((item) => item.trim()).filter(Boolean);
    await finishAttendance({ area_id: selectedArea, image_base64: imageBase64, report_text: report.trim(), links, attachments });
    setReport("");
    setLinksText("");
    setAttachments([]);
    setMessage("Jornada finalizada com relatório.");
    setMode(null);
    await load();
  }

  function requestFinish(event: FormEvent) {
    event.preventDefault();
    setError(null);
    if (!selectedArea) return setError("Selecione a área trabalhada.");
    if (!report.trim()) return setError("Informe o relatório da atividade antes de finalizar.");
    setMode("finish");
  }

  async function onFiles(files: FileList | null) {
    setError(null);
    if (!files) return;
    const list = Array.from(files);
    if (attachments.length + list.length > maxAttachments) {
      setError("O limite é de 10 anexos por jornada.");
      return;
    }
    for (const file of list) {
      if (!(allowedTypes.includes(file.type) || file.type.startsWith("image/"))) {
        setError("Anexos aceitos: PDF e imagens.");
        return;
      }
      if (file.size > maxAttachmentSize) {
        setError("Cada anexo deve ter no máximo 2 MB.");
        return;
      }
    }
    const next = await Promise.all(list.map(fileToAttachment));
    setAttachments((current) => current.concat(next));
  }

  async function submitAdjustment(event: FormEvent) {
    event.preventDefault();
    if (!adjustTarget) return;
    setAdjustError(null);
    const originalStart = toDateTimeLocal(val(adjustTarget, "started_at", "StartedAt"));
    const originalEnd = toDateTimeLocal(val(adjustTarget, "ended_at", "EndedAt"));
    if (!adjustStart && !adjustEnd) {
      setAdjustError("Informe pelo menos um horário para ajustar.");
      return;
    }
    if (!adjustReason.trim()) {
      setAdjustError("Informe a justificativa do ajuste.");
      return;
    }
    if (adjustStart && Number.isNaN(new Date(adjustStart).getTime())) {
      setAdjustError("O novo início não é uma data válida.");
      return;
    }
    if (adjustEnd && Number.isNaN(new Date(adjustEnd).getTime())) {
      setAdjustError("O novo encerramento não é uma data válida.");
      return;
    }
    if (adjustStart && adjustEnd && new Date(adjustStart) >= new Date(adjustEnd)) {
      setAdjustError("O início precisa ser anterior ao encerramento.");
      return;
    }
    if ((adjustStart || originalStart) === originalStart && (adjustEnd || originalEnd) === originalEnd) {
      setAdjustError("Altere pelo menos um horário antes de enviar.");
      return;
    }
    try {
      setAdjustSubmitting(true);
      await createAttendanceAdjustment(val(adjustTarget, "id", "ID") ?? "", {
        requestedStartedAt: adjustStart ? new Date(adjustStart).toISOString() : undefined,
        requestedFinishedAt: adjustEnd ? new Date(adjustEnd).toISOString() : undefined,
        reason: adjustReason.trim(),
      });
      setAdjustTarget(null);
      setAdjustReason("");
      setAdjustStart("");
      setAdjustEnd("");
      setMessage("Solicitação de ajuste enviada para aprovação.");
      await load();
    } catch (err) {
      setAdjustError(err instanceof Error ? err.message : "Falha ao solicitar ajuste.");
    } finally {
      setAdjustSubmitting(false);
    }
  }

  function openAdjustment(item: WorkSession) {
    setSelected(null);
    setAdjustTarget(item);
    setAdjustStart(toDateTimeLocal(val(item, "started_at", "StartedAt")));
    setAdjustEnd(toDateTimeLocal(val(item, "ended_at", "EndedAt")));
    setAdjustReason("");
    setAdjustError(null);
  }

  return (
    <DashboardLayout>
      <PageHeader eyebrow="Presença" title="Ponto facial" subtitle="Entrada e saída exigem reconhecimento facial do próprio membro." />
      {message ? <Alert tone="success">{message}</Alert> : null}
      {error ? <Alert tone="danger">{error}</Alert> : null}
      <section className="metric-grid">
        <StatCard label="Jornada atual" value={current ? "Em andamento" : "Sem ponto aberto"} />
        <StatCard label="Registros recentes" value={items.length} />
        <StatCard label="Pontos abertos" value={openItems} />
        <StatCard label="Horas finalizadas" value={`${finishedHours.toFixed(1)}h`} />
      </section>
      <Card>
        <h3>{current ? "Finalizar jornada" : "Iniciar jornada"}</h3>
        {current ? (
          <form className="form-stack" onSubmit={requestFinish}>
            <Select label="Área trabalhada" value={selectedArea} onChange={(event) => setSelectedArea(event.target.value)} required>
              <option value="">Selecione a área</option>
              {areas.map((area) => <option key={areaID(area)} value={areaID(area)}>{areaText(area)}</option>)}
            </Select>
            <Textarea label="Relatório obrigatório" value={report} onChange={(event) => setReport(event.target.value)} required counter />
            <Textarea label="Links do relatório" value={linksText} onChange={(event) => setLinksText(event.target.value)} placeholder="Um link por linha" />
            <Input label="Anexos PDF ou imagens" type="file" accept="application/pdf,image/*" multiple onChange={(event) => onFiles(event.currentTarget.files)} />
            {attachments.length ? <p className="text-muted">{attachments.length} anexo(s) selecionado(s). Limite: 10.</p> : null}
            <Button>Finalizar com reconhecimento facial</Button>
          </form>
        ) : (
          <div className="action-row">
            <Button onClick={() => setMode("start")}>Iniciar jornada</Button>
          </div>
        )}
      </Card>
      <Card>
        <h3>Histórico recente</h3>
        <div className="attendance-list">
          {items.length === 0 ? <EmptyState title="Nenhum ponto registrado" text="As jornadas iniciadas com reconhecimento facial aparecerão aqui." /> : items.map((item) => (
            <div className="attendance-row" key={val(item, "id", "ID")}>
              <div>
                <strong>{statusLabel(val(item, "status", "Status"))}</strong>
                <span>{item.area_name || "Área não informada"}</span>
              </div>
              <div><small>Início</small><span>{formatDateTime(val(item, "started_at", "StartedAt"))}</span></div>
              <div><small>Fim</small><span>{formatDateTime(val(item, "ended_at", "EndedAt"))}</span></div>
              <div><small>Duração</small><span>{durationLabel(item.duration_hours)}</span></div>
              <div className="attendance-actions">
                <Button variant="outline" size="sm" onClick={() => setSelected(item)}>Detalhes</Button>
                <Button variant="ghost" size="sm" onClick={() => openAdjustment(item)} disabled={val(item, "status", "Status") === "open"}>Ajustar</Button>
              </div>
            </div>
          ))}
        </div>
      </Card>
      <FacialVerificationModal
        open={mode !== null}
        title={mode === "start" ? "Iniciar jornada" : "Finalizar jornada"}
        description="Confirme sua identidade para registrar o ponto."
        actionLabel={mode === "start" ? "Confirmar entrada" : "Confirmar saída"}
        onCapture={mode === "start" ? start : finish}
        onClose={() => setMode(null)}
      />
      {selected ? (
        <Modal title="Detalhes da jornada" onClose={() => setSelected(null)} actions={<Button onClick={() => openAdjustment(selected)} disabled={val(selected, "status", "Status") === "open"}>Ajustar</Button>}>
          <div className="detail-grid">
            <p><strong>Área</strong><span>{selected.area_name || "Não informada"}</span></p>
            <p><strong>Status</strong><span>{statusLabel(val(selected, "status", "Status"))}</span></p>
            <p><strong>Início</strong><span>{formatDateTime(val(selected, "started_at", "StartedAt"))}</span></p>
            <p><strong>Encerramento</strong><span>{formatDateTime(val(selected, "ended_at", "EndedAt"))}</span></p>
            <p><strong>Duração</strong><span>{durationLabel(selected.duration_hours)}</span></p>
          </div>
          <div><strong>Relatório</strong><p>{selected.report_text || "Sem relatório."}</p></div>
          <div><strong>Links</strong>{selected.links?.length ? selected.links.map((link) => <p key={link.id}><a href={link.url} target="_blank" rel="noreferrer">{link.url}</a></p>) : <p>Sem links.</p>}</div>
          <div><strong>Anexos</strong>{selected.attachments?.length ? selected.attachments.map((item) => <p key={item.id}>{item.file_name} ({item.mime_type})</p>) : <p>Sem anexos.</p>}</div>
          <div><strong>Solicitações de ajuste</strong>{selected.adjustments?.length ? selected.adjustments.map((item) => <p key={item.id}>{statusLabel(item.status)}: {item.reason}</p>) : <p>Sem solicitações.</p>}</div>
        </Modal>
      ) : null}
      {adjustTarget ? (
        <Modal title="Solicitar ajuste" description="A alteração só será aplicada após aprovação de gestor da área." onClose={() => setAdjustTarget(null)}>
          <form className="form-stack" onSubmit={submitAdjustment}>
            <div className="detail-grid">
              <p><strong>Início atual</strong><span>{formatDateTime(val(adjustTarget, "started_at", "StartedAt"))}</span></p>
              <p><strong>Fim atual</strong><span>{formatDateTime(val(adjustTarget, "ended_at", "EndedAt"))}</span></p>
            </div>
            {adjustError ? <Alert tone="danger">{adjustError}</Alert> : null}
            <Input label="Novo início" type="datetime-local" value={adjustStart} onChange={(event) => setAdjustStart(event.target.value)} />
            <Input label="Novo encerramento" type="datetime-local" value={adjustEnd} onChange={(event) => setAdjustEnd(event.target.value)} />
            <Textarea label="Justificativa obrigatória" value={adjustReason} onChange={(event) => setAdjustReason(event.target.value)} required />
            <div className="action-row">
              <Button type="button" variant="outline" onClick={() => setAdjustTarget(null)}>Cancelar</Button>
              <Button loading={adjustSubmitting}>Enviar solicitação</Button>
            </div>
          </form>
        </Modal>
      ) : null}
    </DashboardLayout>
  );
}
