import { FormEvent, useEffect, useMemo, useState } from "react";
import { useNavigate, useParams } from "react-router-dom";
import { Alert, Badge, Button, Card, Modal, PageHeader, Select, Textarea } from "../../components/ui";
import { AdminLayout } from "../../layouts/AdminLayout";
import { approveRegistration, areas, getRegistration, Registration, rejectRegistration } from "../../lib/api";
import { statusLabel, statusTone } from "../../lib/status";

export function RegistrationDetailPage() {
  const { id = "" } = useParams();
  const navigate = useNavigate();
  const [item, setItem] = useState<Registration | null>(null);
  const [modal, setModal] = useState<"approve" | "reject" | null>(null);
  const [area1, setArea1] = useState("programacao");
  const [area2, setArea2] = useState("");
  const [managerArea, setManagerArea] = useState("");
  const [reason, setReason] = useState("");
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    getRegistration(id).then(setItem).catch((err) => setError(err instanceof Error ? err.message : "Falha ao carregar solicitação"));
  }, [id]);

  const selectedAreas = useMemo(() => [area1, area2].filter(Boolean), [area1, area2]);

  async function approve(e: FormEvent) {
    e.preventDefault();
    setError(null);
    if (managerArea && !selectedAreas.includes(managerArea)) {
      setError("O gestor precisa gerenciar uma das áreas selecionadas.");
      return;
    }
    const selected = selectedAreas.map((slug) => ({ area_slug: slug, is_manager: slug === managerArea }));
    await approveRegistration(id, selected);
    navigate("/admin/registrations");
  }

  async function reject(e: FormEvent) {
    e.preventDefault();
    await rejectRegistration(id, reason);
    navigate("/admin/registrations");
  }

  return (
    <AdminLayout>
      <PageHeader eyebrow="Detalhe" title={item?.full_name ?? "Solicitação"} subtitle="A aprovação exige 1 ou 2 áreas. Defina gestão apenas nas áreas atribuídas." />
      {error ? <Alert tone="danger">{error}</Alert> : null}
      {item ? (
        <Card>
          <div className="detail-grid">
            <p><strong>CPF</strong><span>{item.cpf_masked}</span></p>
            <p><strong>Email</strong><span>{item.email}</span></p>
            <p><strong>Telefone</strong><span>{item.phone}</span></p>
            <p><strong>Nascimento</strong><span>{new Date(item.birth_date).toLocaleDateString("pt-BR")}</span></p>
            <p><strong>Responsável</strong><span>{item.responsible_full_name || "Não informado"}</span></p>
            <p><strong>Email do responsável</strong><span>{item.responsible_email || "Não informado"}</span></p>
            <p><strong>CPF do responsável</strong><span>{item.responsible_cpf || "Não informado"}</span></p>
            <p><strong>Telefone do responsável</strong><span>{item.responsible_phone || "Não informado"}</span></p>
            <p><strong>Status</strong><Badge tone={statusTone(item.status)}>{statusLabel(item.status)}</Badge></p>
            <p><strong>Email confirmado</strong><Badge tone={item.email_confirmed ? "success" : "warning"}>{item.email_confirmed ? "Sim" : "Não"}</Badge></p>
            <p><strong>Facial cadastrado</strong><Badge tone={item.face_enrolled ? "success" : "warning"}>{item.face_enrolled ? "Sim" : "Não"}</Badge></p>
          </div>
          <div className="action-row" style={{ marginTop: "1rem" }}>
            <Button onClick={() => setModal("approve")} disabled={item.status !== "pending_admin_approval"}>Aprovar</Button>
            <Button variant="danger" onClick={() => setModal("reject")} disabled={item.status === "approved" || item.status === "rejected"}>Rejeitar</Button>
          </div>
        </Card>
      ) : <p>Carregando...</p>}
      {modal === "approve" ? (
        <Modal title="Aprovar cadastro" description="Defina as áreas e, se necessário, uma única gestão." onClose={() => setModal(null)}>
          <form className="form-stack" onSubmit={approve}>
            <Select label="Área 1" value={area1} onChange={(e) => { setArea1(e.target.value); if (managerArea && ![e.target.value, area2].includes(managerArea)) setManagerArea(""); }}>
              {areas.map(([slug, label]) => <option key={slug} value={slug}>{label}</option>)}
            </Select>
            <Select label="Área 2 opcional" value={area2} onChange={(e) => { setArea2(e.target.value); if (managerArea && ![area1, e.target.value].includes(managerArea)) setManagerArea(""); }}>
              <option value="">Nenhuma</option>
              {areas.filter(([slug]) => slug !== area1).map(([slug, label]) => <option key={slug} value={slug}>{label}</option>)}
            </Select>
            <Select label="Gestão opcional" value={managerArea} onChange={(e) => setManagerArea(e.target.value)}>
              <option value="">Não tornar gestor</option>
              {selectedAreas.map((slug) => <option key={slug} value={slug}>{areas.find(([areaSlug]) => areaSlug === slug)?.[1]}</option>)}
            </Select>
            <Button>Confirmar aprovação</Button>
          </form>
        </Modal>
      ) : null}
      {modal === "reject" ? (
        <Modal title="Rejeitar cadastro" description="Informe um motivo humano e objetivo para o candidato." onClose={() => setModal(null)}>
          <form className="form-stack" onSubmit={reject}>
            <Textarea label="Motivo" value={reason} onChange={(e) => setReason(e.target.value)} required />
            <Button variant="danger">Confirmar rejeição</Button>
          </form>
        </Modal>
      ) : null}
    </AdminLayout>
  );
}
