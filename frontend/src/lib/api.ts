export type RegisterStartPayload = { full_name: string; birth_date: string; cpf: string; phone: string; email: string; password: string; password_confirmation: string; responsibleFullName: string; responsibleEmail: string; responsibleCPF: string; responsiblePhone: string };
export type RegisterStartResponse = { registration_id: string; registration_token: string; status: string; expires_at: string; message?: string };
export type RegisterFacePayload = { registration_token: string; image_base64: string };
export type LoginPayload = { identifier: string; password: string };
export type LoginResponse = { message?: string; user_type: "admin" | "user"; redirect_to: "/admin" | "/dashboard" };
export type FaceLoginPayload = { image_base64: string };
export type AdminLoginPayload = { email: string; password: string };
export type Registration = { id: string; full_name: string; cpf_masked: string; email: string; phone: string; birth_date: string; responsible_full_name?: string; responsible_email?: string; responsible_cpf?: string; responsible_phone?: string; status: string; email_confirmed: boolean; face_enrolled: boolean; created_at: string; updated_at: string; has_face_template?: boolean; rejected_reason?: string | null; approved_area?: string | null };
export type PermissionSet = { admin?: boolean; manager?: boolean; area_manager?: boolean };
export type UserAreaAssignment = { id?: string; slug?: string; name?: string; is_manager?: boolean; IsManager?: boolean };
export type User = {
  id: string;
  email: string;
  full_name: string;
  cpf_masked: string;
  phone: string;
  area: string | null;
  status: string;
  face_enrolled: boolean;
  created_at: string;
  role?: string;
  permissions?: PermissionSet;
  areas?: UserAreaAssignment[];
  blocked_until?: string | null;
  disabled_at?: string | null;
  hours_worked?: number;
  minimum_hours?: number;
  hours_balance?: number;
  hours_missing?: number;
  requirement_status?: "ok" | "behind";
  birth_date?: string;
  email_confirmed?: boolean;
  responsible_full_name?: string;
  responsible_email?: string;
  responsible_cpf?: string;
  responsible_phone?: string;
};
export type SystemStatus = { backend: string; database: string; facial: { health: string; ready: boolean } };
export type FacialStatus = { ok: boolean; service: "facial"; status: string; ready: boolean; message: string };
export type FacialMe = { user_id: string; has_facial: boolean; face_status: "enrolled" | "missing" };
export type AdminSessionResponse = { authenticated: boolean; admin: { email: string } };
export type AdminProfile = { email: string; isAdmin: true; hasFacial: boolean };
export type AdminFacialStatus = { userId: string; isAdmin: true; hasFacial: boolean; shouldPromptFacialSetup: boolean };
export const areas = [
  ["programacao", "Programação"],
  ["projetos", "Projetos"],
  ["engenharia", "Engenharia"],
  ["gestao", "Gestão"],
  ["social_media", "Social Media"],
  ["prototipagem_3d", "Prototipagem 3D"]
] as const;

async function req<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(path, { ...init, credentials: "include", headers: { "Content-Type": "application/json", ...(init?.headers ?? {}) } });
  const contentType = response.headers.get("content-type") ?? "";
  const data = contentType.includes("application/json") ? await response.json() : null;
  if (data && typeof data === "object" && "ok" in data) {
    if (!response.ok || data.ok === false) {
      const message = typeof data.error?.message === "string" ? data.error.message : "Falha na requisição";
      throw new Error(message);
    }
    return data.data as T;
  }
  if (data && typeof data === "object" && "success" in data) {
    if (!response.ok || data.success === false) {
      const message = typeof data.error?.message === "string" ? data.error.message : "Falha na requisição";
      throw new Error(message);
    }
    return data.data as T;
  }
  if (!response.ok) throw new Error(data?.error ?? "Falha na requisição");
  return data as T;
}

export function registerStart(payload: RegisterStartPayload) { return req<RegisterStartResponse>("/api/v1/auth/register/start", { method: "POST", body: JSON.stringify(payload) }); }
export const registerPrecheck = registerStart;
export function registerFace(payload: RegisterFacePayload) { return req<{ message: string; registration_id: string; status: string }>("/api/v1/auth/register/face", { method: "POST", body: JSON.stringify(payload) }); }
export function verifyRegistrationEmail(payload: { registration_token: string; code: string }) { return req<{ message: string; registration_id: string; status: string }>("/api/v1/auth/register/email/verify", { method: "POST", body: JSON.stringify(payload) }); }
export function resendRegistrationEmail(payload: { registration_token: string }) { return req<{ message: string }>("/api/v1/auth/email/send-code", { method: "POST", body: JSON.stringify(payload) }); }
export function getRegistrationStatus(id: string) { return req<Registration>(`/api/v1/auth/register/status/${id}`); }
export function login(payload: LoginPayload) { return req<LoginResponse>("/api/v1/auth/login", { method: "POST", body: JSON.stringify(payload) }); }
export function faceLogin(payload: FaceLoginPayload) { return req<{ message: string }>("/api/v1/auth/login/face", { method: "POST", body: JSON.stringify(payload) }); }
export function systemStatus() { return req<SystemStatus>("/api/v1/system/status"); }
export function facialStatus() { return req<FacialStatus>("/api/v1/facial/status"); }
export function facialMe() { return req<FacialMe>("/api/v1/facial/me"); }
export function facialEnroll(imageBase64: string) { return req<{ has_facial: boolean; message: string }>("/api/v1/facial/enroll", { method: "POST", body: JSON.stringify({ image_base64: imageBase64 }) }); }
export function facialVerify(imageBase64: string) { return req<{ verified: boolean; message: string }>("/api/v1/facial/verify", { method: "POST", body: JSON.stringify({ image_base64: imageBase64 }) }); }
export function facialDeleteMe() { return req<{ has_facial: boolean; message: string }>("/api/v1/facial/me", { method: "DELETE" }); }
export function logout() { return req<{ message: string }>("/api/v1/auth/logout", { method: "POST" }); }
export function authSession() { return req<{ authenticated: boolean; user: User }>("/api/v1/auth/me"); }
export function dashboardMe() { return req<User>("/api/v1/dashboard/me"); }
export function adminLogin(payload: AdminLoginPayload) { return req<LoginResponse>("/api/v1/admin/login", { method: "POST", body: JSON.stringify(payload) }); }
export function adminLogout() { return req<{ message: string }>("/api/v1/admin/logout", { method: "POST" }); }
export function adminSession() { return req<AdminSessionResponse>("/api/v1/admin/me"); }
export function adminDashboard() { return req<{ pending_registrations: number; approved_users: number; rejected_registrations: number; facial_active: boolean; backend_status: string; facial_status: string }>("/api/v1/admin/dashboard"); }
export function listRegistrations(status = "") { const qs = status ? `?status=${encodeURIComponent(status)}` : ""; return req<{ items: Registration[] }>(`/api/v1/admin/registrations${qs}`); }
export function getRegistration(id: string) { return req<Registration>(`/api/v1/admin/registrations/${id}`); }
export function approveRegistration(id: string, area: string | { area_slug: string; is_manager: boolean }[]) { const payload = Array.isArray(area) ? { areas: area } : { area }; return req<{ message: string; user: User }>(`/api/v1/admin/registrations/${id}/approve`, { method: "POST", body: JSON.stringify(payload) }); }
export function rejectRegistration(id: string, reason: string) { return req<{ message: string }>(`/api/v1/admin/registrations/${id}/reject`, { method: "POST", body: JSON.stringify({ reason }) }); }
export function listUsers() { return req<{ items: User[] }>("/api/v1/admin/users"); }
export function internalAdminMe() { return req<AdminProfile>("/api/internal/me"); }
export function getAdminFacialStatus() { return req<AdminFacialStatus>("/api/internal/me/facial-status"); }
export function updateAdminEmail(email: string) { return req<{ email: string }>("/api/internal/me/email", { method: "PATCH", body: JSON.stringify({ email }) }); }
export function updateAdminPassword(password: string, passwordConfirmation: string) { return req<Record<string, never>>("/api/internal/me/password", { method: "PATCH", body: JSON.stringify({ password, password_confirmation: passwordConfirmation }) }); }
export function saveAdminFacial(imageBase64: string) { return req<{ hasFacial: boolean }>("/api/internal/me/facial", { method: "POST", body: JSON.stringify({ image_base64: imageBase64 }) }); }
export function deleteAdminFacial() { return req<{ hasFacial: boolean }>("/api/internal/me/facial", { method: "DELETE" }); }
export function internalListUsers() { return req<{ items: User[] }>("/api/internal/admin/users"); }
export function updateUserEmailAsAdmin(id: string, email: string) { return req<{ id: string; email: string }>(`/api/internal/admin/users/${id}/email`, { method: "PATCH", body: JSON.stringify({ email }) }); }
export function updateUserPasswordAsAdmin(id: string, password: string, passwordConfirmation: string) { return req<{ id: string }>(`/api/internal/admin/users/${id}/password`, { method: "PATCH", body: JSON.stringify({ password, password_confirmation: passwordConfirmation }) }); }
export function forgotPassword(email: string) { return req<{ message: string }>("/api/v1/auth/password/forgot", { method: "POST", body: JSON.stringify({ email }) }); }
export function verifyPasswordCode(email: string, code: string) { return req<{ reset_token: string }>("/api/v1/auth/password/verify-code", { method: "POST", body: JSON.stringify({ email, code }) }); }
export function resetPassword(payload: { email: string; reset_token: string; password: string; password_confirmation: string }) { return req<{ message: string }>("/api/v1/auth/password/reset", { method: "POST", body: JSON.stringify(payload) }); }

export type Area = { ID?: string; id?: string; Slug?: string; slug?: string; Name?: string; name?: string };
export type CalendarEvent = { ID?: string; id?: string; Title?: string; title?: string; Description?: string; description?: string; AreaID?: string; area_id?: string; AreaSlug?: string; area_slug?: string; AreaName?: string; area_name?: string; CreatedByName?: string; created_by_name?: string; StartsAt?: string; starts_at?: string; EndsAt?: string | null; ends_at?: string | null; EventType?: string; event_type?: string; TargetType?: "area" | "member"; target_type?: "area" | "member"; TargetUserID?: string | null; target_user_id?: string | null; Location?: string; location?: string; MeetingURL?: string | null; meeting_url?: string | null; Status?: string; status?: string; Assignees?: User[]; assignees?: User[] };
export type EventParticipant = { user_id: string; full_name: string; email: string; status: string; attendance_source: string; attendance_entry_id?: string | null; checked_in_at?: string | null; checked_out_at?: string | null; notes?: string; live?: boolean; presence_minutes?: number };
export type EventAttendanceReport = { event: CalendarEvent; total_invited: number; total_attended: number; total_missed: number; total_excused: number; live_present?: number; attendance_percent: number; total_presence_minutes?: number; average_presence_minutes?: number; criteria: string; participants: EventParticipant[] };
export type RequiredSchedule = { ID?: string; id?: string; AreaID?: string; area_id?: string; AreaName?: string; area_name?: string; UserID?: string; user_id?: string; Weekday?: number; weekday?: number; StartTime?: string; start_time?: string; EndTime?: string; end_time?: string; Scope?: string; scope?: string };
export type WorkSession = { ID?: string; id?: string; UserID?: string; user_id?: string; AreaID?: string; area_id?: string; area_slug?: string; area_name?: string; Status?: string; status?: string; StartedAt?: string; started_at?: string; EndedAt?: string | null; ended_at?: string | null; ReportText?: { String: string; Valid: boolean }; report_text?: string | null; duration_hours?: number; links?: { id: string; url: string }[]; attachments?: { id: string; file_name: string; mime_type: string; size: number }[]; adjustments?: Adjustment[] };
export type Adjustment = { ID?: string; id?: string; WorkSessionID?: string; work_session_id?: string; RequestedByUserID?: string; requested_by_user_id?: string; RequestedByName?: string; requested_by_name?: string; Status?: string; status?: string; Reason?: string; reason?: string; AreaID?: string; area_id?: string; AreaName?: string; area_name?: string; ReviewNote?: string; review_note?: string; RequestedStartAt?: string; requested_start_at?: string; requested_started_at?: string; RequestedEndAt?: string | null; requested_end_at?: string | null; requested_finished_at?: string | null; ReviewedByUserID?: string | null; reviewed_by_user_id?: string | null; ReviewedAt?: string | null; reviewed_at?: string | null };
export type AttendanceAttachmentInput = { file_name: string; mime_type: string; size: number; data_base64: string };
export type AttendanceActivityDay = { date: string; total_hours: number; entries_count: number };
export type AttendanceActivity = { items: AttendanceActivityDay[]; total_hours: number; active_days: number; average_active_hours: number; weekly_average_hours: number; current_streak_days: number };
export type FinancialTransaction = {
  id: string;
  type: "entrada" | "saida";
  amount_cents: number;
  date: string;
  category: string;
  payment_method: string;
  source_type?: string;
  source_name?: string;
  destination_type?: string;
  destination_name?: string;
  description: string;
  notes: string;
  status: "active" | "cancelled";
  created_by_user_id?: string;
  created_by_name?: string;
  updated_by_user_id?: string | null;
  updated_by_name?: string;
  cancelled_at?: string | null;
  created_at: string;
  updated_at: string;
};
export type FinancialTransactionPayload = {
  type: "entrada" | "saida";
  amount_cents: number;
  date: string;
  category: string;
  payment_method: string;
  source_type?: string;
  source_name?: string;
  destination_type?: string;
  destination_name?: string;
  description: string;
  notes?: string;
};
export type FinancialSummary = {
  total_income_cents: number;
  total_expense_cents: number;
  balance_cents: number;
  transactions_count: number;
  largest_income_cents: number;
  largest_expense_cents: number;
  sales_gross_cents?: number;
  sales_cost_cents?: number;
  sales_profit_cents?: number;
  sales_count?: number;
  sales_quantity?: number;
};
export type FinancialReportGroup = {
  key: string;
  label: string;
  total_cents?: number;
  count: number;
  month?: string;
  income_cents?: number;
  expense_cents?: number;
  balance_cents?: number;
};
export type Product = {
  id: string;
  name: string;
  description: string;
  sale_price_cents: number;
  cost_price_cents: number;
  minimum_sale_quantity: number;
  unit_profit_cents: number;
  minimum_sale_revenue_cents: number;
  minimum_sale_cost_cents: number;
  minimum_sale_profit_cents: number;
  status: "active" | "inactive";
  created_by_name?: string;
  updated_by_name?: string;
  created_at: string;
  updated_at: string;
};
export type ProductPayload = {
  name: string;
  description?: string;
  sale_price_cents: number;
  cost_price_cents: number;
  minimum_sale_quantity: number;
  status?: "active" | "inactive";
};
export type Sale = {
  id: string;
  product_id: string;
  product_name: string;
  quantity: number;
  unit_sale_price_cents: number;
  unit_cost_price_cents: number;
  gross_amount_cents: number;
  total_cost_cents: number;
  profit_cents: number;
  payment_method: string;
  buyer_name: string;
  notes: string;
  financial_transaction_id?: string | null;
  created_by_name?: string;
  status: "active" | "cancelled";
  created_at: string;
  updated_at: string;
  cancelled_at?: string | null;
};
export type SalePayload = {
  product_id: string;
  quantity: number;
  payment_method: string;
  buyer_name?: string;
  notes?: string;
  date?: string;
};
export type ProductSalesReport = {
  product_id: string;
  product_name: string;
  quantity_sold: number;
  gross_amount_cents: number;
  total_cost_cents: number;
  profit_cents: number;
  sales_count: number;
  average_ticket_cents: number;
  margin_percent: number;
};

export function listAreas() { return req<{ items: Area[] }>("/api/v1/areas"); }
export function listManagedAreas() { return req<{ items: Area[] }>("/api/v1/managed-areas"); }
export function listAreaMembers(areaId: string) { return req<{ items: User[] }>(`/api/v1/areas/${areaId}/members`); }
export function listCalendarEvents(params: Record<string, string> = {}) { const qs = new URLSearchParams(params).toString(); return req<{ items: CalendarEvent[] }>(`/api/v1/calendar/events${qs ? `?${qs}` : ""}`); }
export function createCalendarEvent(payload: { title: string; description?: string; area_id?: string; areaId?: string; event_type?: string; targetType?: "area" | "member"; targetUserId?: string; starts_at?: string; startsAt?: string; ends_at?: string; endsAt?: string; location?: string; meetingUrl?: string | null; assignee_ids?: string[] }) { return req<CalendarEvent>("/api/v1/calendar/events", { method: "POST", body: JSON.stringify(payload) }); }
export function deleteCalendarEvent(id: string) { return req<{ message: string }>(`/api/v1/calendar/events/${id}`, { method: "DELETE" }); }
export function listManagerEvents() { return req<{ items: CalendarEvent[] }>("/api/v1/manager/events"); }
export function createManagerEvent(payload: { title: string; description?: string; areaId: string; targetType: "area" | "member"; targetUserId?: string; startsAt: string; endsAt: string; location?: string; meetingUrl?: string | null }) { return req<CalendarEvent>("/api/v1/manager/events", { method: "POST", body: JSON.stringify(payload) }); }
export function updateManagerEvent(id: string, payload: { title: string; description?: string; areaId: string; targetType: "area" | "member"; targetUserId?: string; startsAt: string; endsAt: string; location?: string; meetingUrl?: string | null }) { return req<CalendarEvent>(`/api/v1/manager/events/${id}`, { method: "PATCH", body: JSON.stringify(payload) }); }
export function deleteManagerEvent(id: string) { return req<{ message: string }>(`/api/v1/manager/events/${id}`, { method: "DELETE" }); }
export function getManagerEventAttendance(id: string) { return req<EventAttendanceReport>(`/api/v1/manager/events/${id}/attendance`); }
export function managerEventAttendanceCSVURL(id: string) { return `/api/v1/manager/events/${id}/attendance.csv`; }
export function updateManagerEventParticipant(eventId: string, userId: string, payload: { status: string; notes?: string }) { return req<EventAttendanceReport>(`/api/v1/manager/events/${eventId}/participants/${userId}`, { method: "PATCH", body: JSON.stringify(payload) }); }
export function cancelManagerEvent(id: string) { return req<{ message: string }>(`/api/v1/manager/events/${id}/cancel`, { method: "POST" }); }
export function listRequiredSchedules(params: Record<string, string> = {}) { const qs = new URLSearchParams(params).toString(); return req<{ items: RequiredSchedule[] }>(`/api/v1/schedules/required${qs ? `?${qs}` : ""}`); }
export function createAreaSchedule(payload: { area_id: string; weekday: number; start_time: string; end_time?: string }) { return req<RequiredSchedule>("/api/v1/schedules/required/area", { method: "POST", body: JSON.stringify(payload) }); }
export function createMemberSchedule(payload: { area_id: string; user_id: string; weekday: number; start_time: string; end_time?: string }) { return req<RequiredSchedule>("/api/v1/schedules/required/member", { method: "POST", body: JSON.stringify(payload) }); }
export function attendanceMe() { return req<{ items: WorkSession[]; current?: WorkSession }>("/api/v1/attendance/me"); }
export function attendanceActivity() { return req<AttendanceActivity>("/api/v1/dashboard/me/activity"); }
export function attendanceDetail(id: string) { return req<WorkSession>(`/api/v1/attendance/${id}`); }
export function startAttendance(payload: { area_id?: string; image_base64: string }) { return req<WorkSession>("/api/v1/attendance/start", { method: "POST", body: JSON.stringify(payload) }); }
export function finishAttendance(payload: { area_id: string; image_base64: string; report_text: string; links?: string[]; attachments?: AttendanceAttachmentInput[] }) { return req<WorkSession>("/api/v1/attendance/finish", { method: "POST", body: JSON.stringify(payload) }); }
export function createAdjustment(payload: { work_session_id?: string; area_id?: string; requested_start_at: string; requested_end_at?: string; reason: string }) { return req<Adjustment>("/api/v1/attendance/adjustments", { method: "POST", body: JSON.stringify(payload) }); }
export function createAttendanceAdjustment(id: string, payload: { requestedStartedAt?: string; requestedFinishedAt?: string; reason: string }) { return req<Adjustment>(`/api/v1/attendance/${id}/adjustments`, { method: "POST", body: JSON.stringify(payload) }); }
export function listAdjustments(status = "") { const qs = status ? `?status=${encodeURIComponent(status)}` : ""; return req<{ items: Adjustment[] }>(`/api/v1/attendance/adjustments${qs}`); }
export function listPendingReviewAdjustments() { return req<{ items: Adjustment[] }>("/api/v1/attendance/adjustments/pending"); }
export function reviewAdjustment(id: string, status: "approve" | "reject", reviewNote = "") { return req<Adjustment>(`/api/v1/attendance/adjustments/${id}/${status}`, { method: "POST", body: JSON.stringify({ reviewNote }) }); }
export function reportsDashboard(params: Record<string, string> = {}) { const qs = new URLSearchParams(params).toString(); return req<Record<string, unknown>>(`/api/v1/reports/dashboard${qs ? `?${qs}` : ""}`); }
export function reportExportURL(params: Record<string, string> = {}) { const qs = new URLSearchParams(params).toString(); return `/api/v1/reports/export.csv${qs ? `?${qs}` : ""}`; }
export function listFinancialTransactions(params: Record<string, string> = {}) { const qs = new URLSearchParams(params).toString(); return req<{ items: FinancialTransaction[] }>(`/api/v1/financeiro/movimentacoes${qs ? `?${qs}` : ""}`); }
export function getFinancialTransaction(id: string) { return req<FinancialTransaction>(`/api/v1/financeiro/movimentacoes/${id}`); }
export function createFinancialTransaction(payload: FinancialTransactionPayload) { return req<FinancialTransaction>("/api/v1/financeiro/movimentacoes", { method: "POST", body: JSON.stringify(payload) }); }
export function updateFinancialTransaction(id: string, payload: FinancialTransactionPayload) { return req<FinancialTransaction>(`/api/v1/financeiro/movimentacoes/${id}`, { method: "PATCH", body: JSON.stringify(payload) }); }
export function cancelFinancialTransaction(id: string) { return req<{ message: string }>(`/api/v1/financeiro/movimentacoes/${id}/cancelar`, { method: "PATCH" }); }
export function financialSummary(params: Record<string, string> = {}) { const qs = new URLSearchParams(params).toString(); return req<FinancialSummary>(`/api/v1/financeiro/resumo${qs ? `?${qs}` : ""}`); }
export function financialIncomeReport(params: Record<string, string> = {}) { const qs = new URLSearchParams(params).toString(); return req<{ summary: FinancialSummary; items: FinancialTransaction[]; groups: FinancialReportGroup[]; categories: FinancialReportGroup[] }>(`/api/v1/financeiro/relatorios/entradas${qs ? `?${qs}` : ""}`); }
export function financialExpenseReport(params: Record<string, string> = {}) { const qs = new URLSearchParams(params).toString(); return req<{ summary: FinancialSummary; items: FinancialTransaction[]; groups: FinancialReportGroup[]; categories: FinancialReportGroup[] }>(`/api/v1/financeiro/relatorios/saidas${qs ? `?${qs}` : ""}`); }
export function financialPaymentMethodsReport(params: Record<string, string> = {}) { const qs = new URLSearchParams(params).toString(); return req<{ items: FinancialReportGroup[] }>(`/api/v1/financeiro/relatorios/formas-pagamento${qs ? `?${qs}` : ""}`); }
export function financialMonthlyReport(params: Record<string, string> = {}) { const qs = new URLSearchParams(params).toString(); return req<{ items: FinancialReportGroup[] }>(`/api/v1/financeiro/relatorios/mensal${qs ? `?${qs}` : ""}`); }
export function financialProductReport(params: Record<string, string> = {}) { const qs = new URLSearchParams(params).toString(); return req<{ items: ProductSalesReport[] }>(`/api/v1/financeiro/relatorios/produtos${qs ? `?${qs}` : ""}`); }
export function financialProfitReport(params: Record<string, string> = {}) { const qs = new URLSearchParams(params).toString(); return req<{ gross_amount_cents: number; total_cost_cents: number; profit_cents: number; quantity_sold: number; sales_count: number; items: ProductSalesReport[] }>(`/api/v1/financeiro/relatorios/lucro${qs ? `?${qs}` : ""}`); }
export function financialExportURL(params: Record<string, string> = {}) { const qs = new URLSearchParams(params).toString(); return `/api/v1/financeiro/relatorios/export.csv${qs ? `?${qs}` : ""}`; }
export function listProducts(params: Record<string, string> = {}) { const qs = new URLSearchParams(params).toString(); return req<{ items: Product[] }>(`/api/v1/produtos${qs ? `?${qs}` : ""}`); }
export function getProduct(id: string) { return req<Product>(`/api/v1/produtos/${id}`); }
export function createProduct(payload: ProductPayload) { return req<Product>("/api/v1/produtos", { method: "POST", body: JSON.stringify(payload) }); }
export function updateProduct(id: string, payload: ProductPayload) { return req<Product>(`/api/v1/produtos/${id}`, { method: "PATCH", body: JSON.stringify(payload) }); }
export function activateProduct(id: string) { return req<Product>(`/api/v1/produtos/${id}/ativar`, { method: "PATCH" }); }
export function deactivateProduct(id: string) { return req<Product>(`/api/v1/produtos/${id}/desativar`, { method: "PATCH" }); }
export function listSales(params: Record<string, string> = {}) { const qs = new URLSearchParams(params).toString(); return req<{ items: Sale[] }>(`/api/v1/vendas${qs ? `?${qs}` : ""}`); }
export function createSale(payload: SalePayload) { return req<Sale>("/api/v1/vendas", { method: "POST", body: JSON.stringify(payload) }); }
export function cancelSale(id: string) { return req<{ message: string }>(`/api/v1/vendas/${id}/cancelar`, { method: "PATCH" }); }
export function blockUser(id: string, payload: { reason: string; ends_at?: string }) { return req<{ message: string }>(`/api/v1/admin/users/${id}/block`, { method: "POST", body: JSON.stringify(payload) }); }
export function unblockUser(id: string) { return req<{ message: string }>(`/api/v1/admin/users/${id}/unblock`, { method: "POST" }); }
export function deleteUser(id: string) { return req<{ message: string }>(`/api/v1/admin/users/${id}`, { method: "DELETE" }); }
export function changeEmailStart(payload: { email: string; image_base64: string }) { return req<{ message: string }>("/api/v1/account/change-email/start", { method: "POST", body: JSON.stringify(payload) }); }
export function changeEmailVerify(payload: { email: string; code: string }) { return req<{ message: string }>("/api/v1/account/change-email/verify", { method: "POST", body: JSON.stringify(payload) }); }
export function changePassword(payload: { password: string; password_confirmation: string; image_base64: string }) { return req<{ message: string }>("/api/v1/account/change-password", { method: "POST", body: JSON.stringify(payload) }); }
