import { FormEvent, useEffect, useState } from "react";
import { Alert, Badge, Button, Card, EmptyState, Modal, PageHeader, Textarea } from "../../components/ui";
import { AdminLayout } from "../../layouts/AdminLayout";
import { DashboardLayout } from "../../layouts/DashboardLayout";
import { Adjustment, listPendingReviewAdjustments, reviewAdjustment } from "../../lib/api";
import { useAuth } from "../../lib/auth";
import { statusLabel, statusTone } from "../../lib/status";

const get = (item: Adjustment, ...keys: string[]) => keys.map((key) => (item as Record<string, unknown>)[key]).find((value) => value !== undefined && value !== null && value !== "") as string | undefined;

function formatDateTime(value?: string | null) {
  if (!value) return "-";
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? "-" : date.toLocaleString("pt-BR", { day: "2-digit", month: "2-digit", year: "numeric", hour: "2-digit", minute: "2-digit" });
}

function areaName(item: Adjustment) {
  return get(item, "AreaName", "area_name") || "Área não informada";
}

function requestedBy(item: Adjustment) {
  return get(item, "RequestedByName", "requested_by_name") || "Membro não informado";
}

export function ManagerAdjustmentsPage() {
  const auth = useAuth();
  const [items, setItems] = useState<Adjustment[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [message, setMessage] = useState<string | null>(null);
  const [reviewTarget, setReviewTarget] = useState<Adjustment | null>(null);
  const [reviewAction, setReviewAction] = useState<"approve" | "reject" | null>(null);
  const [reviewNote, setReviewNote] = useState("");
  const [submitting, setSubmitting] = useState(false);

  async function load() {
    const data = await listPendingReviewAdjustments();
    setItems(data.items);
  }

  useEffect(() => { load().catch((err) => setError(err instanceof Error ? err.message : "Falha ao carregar ajustes")); }, []);

  function openReview(item: Adjustment, action: "approve" | "reject") {
    setError(null);
    setReviewTarget(item);
    setReviewAction(action);
    setReviewNote("");
  }

  async function submitReview(event: FormEvent) {
    event.preventDefault();
    if (!reviewTarget || !reviewAction) return;
    const id = get(reviewTarget, "ID", "id");
    if (!id) {
      setError("Solicitação inválida.");
      return;
    }
    try {
      setSubmitting(true);
      setError(null);
      await reviewAdjustment(id, reviewAction, reviewNote.trim());
      setMessage(reviewAction === "approve" ? "Ajuste aprovado e jornada atualizada." : "Ajuste rejeitado.");
      setReviewTarget(null);
      setReviewAction(null);
      setReviewNote("");
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Falha ao revisar ajuste.");
    } finally {
      setSubmitting(false);
    }
  }

  const Layout = auth.kind === "admin" ? AdminLayout : DashboardLayout;

  return (
    <Layout>
      <PageHeader eyebrow="Gestão" title="Ajustes de horário" subtitle="Aprovação de correções manuais de jornada na sua área." />
      {message ? <Alert tone="success">{message}</Alert> : null}
      {error ? <Alert tone="danger">{error}</Alert> : null}
      <div className="table-list">
        {items.length === 0 ? <EmptyState title="Nenhum ajuste pendente" text="Solicitações de correção aparecerão aqui." /> : items.map((item) => (
          <Card key={get(item, "ID", "id")} className="compact-card">
            <h3>{get(item, "Reason", "reason")}</h3>
            <Badge tone={statusTone(get(item, "Status", "status"))}>{statusLabel(get(item, "Status", "status"))}</Badge>
            <div className="compact-detail-list">
              <p><strong>Membro</strong><span>{requestedBy(item)}</span></p>
              <p><strong>Início solicitado</strong><span>{formatDateTime(get(item, "RequestedStartAt", "requested_start_at", "requested_started_at"))}</span></p>
              <p><strong>Fim solicitado</strong><span>{formatDateTime(get(item, "RequestedEndAt", "requested_end_at", "requested_finished_at"))}</span></p>
              <p><strong>Área</strong><span>{areaName(item)}</span></p>
            </div>
            <div className="action-row">
              <Button onClick={() => openReview(item, "approve")}>Aprovar</Button>
              <Button variant="danger" onClick={() => openReview(item, "reject")}>Rejeitar</Button>
            </div>
          </Card>
        ))}
      </div>
      {reviewTarget && reviewAction ? (
        <Modal title={reviewAction === "approve" ? "Aprovar ajuste" : "Rejeitar ajuste"} description={get(reviewTarget, "Reason", "reason")} onClose={() => setReviewTarget(null)}>
          <form className="form-stack" onSubmit={submitReview}>
            <div className="compact-detail-list">
              <p><strong>Membro</strong><span>{requestedBy(reviewTarget)}</span></p>
              <p><strong>Área</strong><span>{areaName(reviewTarget)}</span></p>
              <p><strong>Início solicitado</strong><span>{formatDateTime(get(reviewTarget, "RequestedStartAt", "requested_start_at", "requested_started_at"))}</span></p>
              <p><strong>Fim solicitado</strong><span>{formatDateTime(get(reviewTarget, "RequestedEndAt", "requested_end_at", "requested_finished_at"))}</span></p>
            </div>
            <Textarea label="Observação da revisão" value={reviewNote} onChange={(event) => setReviewNote(event.target.value)} />
            <div className="action-row">
              <Button type="button" variant="outline" onClick={() => setReviewTarget(null)}>Cancelar</Button>
              <Button type="submit" variant={reviewAction === "reject" ? "danger" : "primary"} loading={submitting}>{reviewAction === "approve" ? "Confirmar aprovação" : "Confirmar rejeição"}</Button>
            </div>
          </form>
        </Modal>
      ) : null}
    </Layout>
  );
}
