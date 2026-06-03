import { Navigate, Route, Routes } from "react-router-dom";
import { AdminProtectedRoute } from "../components/AdminProtectedRoute";
import { ManagerProtectedRoute } from "../components/ManagerProtectedRoute";
import { ProtectedRoute } from "../components/ProtectedRoute";
import { AdminAccessPage } from "../features/admin/AdminAccessPage";
import { AdminPage } from "../features/admin/AdminPage";
import { RegistrationDetailPage } from "../features/admin/RegistrationDetailPage";
import { RegistrationsPage } from "../features/admin/RegistrationsPage";
import { UsersPage } from "../features/admin/UsersPage";
import { AttendancePage } from "../features/attendance/AttendancePage";
import { ForgotPasswordPage } from "../features/auth/ForgotPasswordPage";
import { LoginPage } from "../features/auth/LoginPage";
import { RegisterPage } from "../features/auth/RegisterPage";
import { ResetPasswordPage } from "../features/auth/ResetPasswordPage";
import { VerifyEmailPage } from "../features/auth/VerifyEmailPage";
import { CalendarPage } from "../features/calendar/CalendarPage";
import { DashboardPage } from "../features/dashboard/DashboardPage";
import { FaceLoginPage } from "../features/facial/FaceLoginPage";
import { ManagerAdjustmentsPage } from "../features/manager/ManagerAdjustmentsPage";
import { ManagerEventsPage } from "../features/manager/ManagerEventsPage";
import { ManagerMembersPage } from "../features/manager/ManagerMembersPage";
import { ReportsPage } from "../features/reports/ReportsPage";
import { SettingsPage } from "../features/settings/SettingsPage";

const protectedPage = (page: JSX.Element) => <ProtectedRoute>{page}</ProtectedRoute>;
const adminPage = (page: JSX.Element) => <AdminProtectedRoute>{page}</AdminProtectedRoute>;
const managerPage = (page: JSX.Element) => <ManagerProtectedRoute>{page}</ManagerProtectedRoute>;

export function AppRouter() {
  return <Routes>
    <Route path="/" element={<Navigate to="/login" replace />} />
    <Route path="/login" element={<LoginPage />} />
    <Route path="/login/face" element={<FaceLoginPage />} />
    <Route path="/face-login" element={<Navigate to="/login/face" replace />} />
    <Route path="/admin/login" element={<Navigate to="/login" replace />} />
    <Route path="/register" element={<RegisterPage />} />
    <Route path="/verify-email" element={<VerifyEmailPage />} />
    <Route path="/forgot-password" element={<ForgotPasswordPage />} />
    <Route path="/reset-password" element={<ResetPasswordPage />} />
    <Route path="/dashboard" element={protectedPage(<DashboardPage />)} />
    <Route path="/calendar" element={protectedPage(<CalendarPage />)} />
    <Route path="/attendance" element={protectedPage(<AttendancePage />)} />
    <Route path="/settings" element={protectedPage(<SettingsPage />)} />
    <Route path="/manager" element={<Navigate to="/manager/events" replace />} />
    <Route path="/manager/events" element={managerPage(<ManagerEventsPage />)} />
    <Route path="/manager/members" element={managerPage(<ManagerMembersPage />)} />
    <Route path="/manager/calendar" element={managerPage(<CalendarPage />)} />
    <Route path="/manager/attendance" element={managerPage(<AttendancePage />)} />
    <Route path="/manager/adjustments" element={managerPage(<ManagerAdjustmentsPage />)} />
    <Route path="/manager/reports" element={managerPage(<ReportsPage />)} />
    <Route path="/reports" element={managerPage(<ReportsPage />)} />
    <Route path="/admin" element={adminPage(<AdminPage />)} />
    <Route path="/admin/registrations" element={adminPage(<RegistrationsPage />)} />
    <Route path="/admin/registrations/:id" element={adminPage(<RegistrationDetailPage />)} />
    <Route path="/admin/users" element={adminPage(<UsersPage />)} />
    <Route path="/admin/calendar" element={adminPage(<CalendarPage />)} />
    <Route path="/admin/events" element={adminPage(<ManagerEventsPage />)} />
    <Route path="/admin/adjustments" element={adminPage(<ManagerAdjustmentsPage />)} />
    <Route path="/admin/reports" element={adminPage(<ReportsPage />)} />
    <Route path="/admin/access" element={adminPage(<AdminAccessPage />)} />
    <Route path="*" element={<Navigate to="/login" replace />} />
  </Routes>;
}
