import { lazy, Suspense } from "react";
import { Navigate, Route, Routes } from "react-router-dom";
import { AdminProtectedRoute } from "../components/AdminProtectedRoute";
import { FinanceProtectedRoute } from "../components/FinanceProtectedRoute";
import { ManagerProtectedRoute } from "../components/ManagerProtectedRoute";
import { ProtectedRoute } from "../components/ProtectedRoute";

const AdminAccessPage = lazy(() => import("../features/admin/AdminAccessPage").then((module) => ({ default: module.AdminAccessPage })));
const AdminPage = lazy(() => import("../features/admin/AdminPage").then((module) => ({ default: module.AdminPage })));
const AdminSettingsPage = lazy(() => import("../features/admin/AdminSettingsPage").then((module) => ({ default: module.AdminSettingsPage })));
const RegistrationDetailPage = lazy(() => import("../features/admin/RegistrationDetailPage").then((module) => ({ default: module.RegistrationDetailPage })));
const RegistrationsPage = lazy(() => import("../features/admin/RegistrationsPage").then((module) => ({ default: module.RegistrationsPage })));
const UsersPage = lazy(() => import("../features/admin/UsersPage").then((module) => ({ default: module.UsersPage })));
const AttendancePage = lazy(() => import("../features/attendance/AttendancePage").then((module) => ({ default: module.AttendancePage })));
const ForgotPasswordPage = lazy(() => import("../features/auth/ForgotPasswordPage").then((module) => ({ default: module.ForgotPasswordPage })));
const LoginPage = lazy(() => import("../features/auth/LoginPage").then((module) => ({ default: module.LoginPage })));
const RegisterPage = lazy(() => import("../features/auth/RegisterPage").then((module) => ({ default: module.RegisterPage })));
const ResetPasswordPage = lazy(() => import("../features/auth/ResetPasswordPage").then((module) => ({ default: module.ResetPasswordPage })));
const VerifyEmailPage = lazy(() => import("../features/auth/VerifyEmailPage").then((module) => ({ default: module.VerifyEmailPage })));
const CalendarPage = lazy(() => import("../features/calendar/CalendarPage").then((module) => ({ default: module.CalendarPage })));
const DashboardPage = lazy(() => import("../features/dashboard/DashboardPage").then((module) => ({ default: module.DashboardPage })));
const FaceLoginPage = lazy(() => import("../features/facial/FaceLoginPage").then((module) => ({ default: module.FaceLoginPage })));
const FinancePage = lazy(() => import("../features/finance/FinancePage").then((module) => ({ default: module.FinancePage })));
const ProductsPage = lazy(() => import("../features/products/ProductsPage").then((module) => ({ default: module.ProductsPage })));
const ManagerAdjustmentsPage = lazy(() => import("../features/manager/ManagerAdjustmentsPage").then((module) => ({ default: module.ManagerAdjustmentsPage })));
const ManagerEventsPage = lazy(() => import("../features/manager/ManagerEventsPage").then((module) => ({ default: module.ManagerEventsPage })));
const ReportsPage = lazy(() => import("../features/reports/ReportsPage").then((module) => ({ default: module.ReportsPage })));
const SettingsPage = lazy(() => import("../features/settings/SettingsPage").then((module) => ({ default: module.SettingsPage })));

const suspensePage = (page: JSX.Element) => <Suspense fallback={<div className="screen-center text-muted">Carregando página...</div>}>{page}</Suspense>;
const protectedPage = (page: JSX.Element) => <ProtectedRoute>{suspensePage(page)}</ProtectedRoute>;
const adminPage = (page: JSX.Element) => <AdminProtectedRoute>{suspensePage(page)}</AdminProtectedRoute>;
const managerPage = (page: JSX.Element) => <ManagerProtectedRoute>{suspensePage(page)}</ManagerProtectedRoute>;
const financePage = (page: JSX.Element) => <FinanceProtectedRoute>{suspensePage(page)}</FinanceProtectedRoute>;

export function AppRouter() {
  return <Routes>
    <Route path="/" element={<Navigate to="/login" replace />} />
    <Route path="/login" element={suspensePage(<LoginPage />)} />
    <Route path="/login/face" element={suspensePage(<FaceLoginPage />)} />
    <Route path="/face-login" element={<Navigate to="/login/face" replace />} />
    <Route path="/admin/login" element={<Navigate to="/login" replace />} />
    <Route path="/register" element={suspensePage(<RegisterPage />)} />
    <Route path="/verify-email" element={suspensePage(<VerifyEmailPage />)} />
    <Route path="/forgot-password" element={suspensePage(<ForgotPasswordPage />)} />
    <Route path="/reset-password" element={suspensePage(<ResetPasswordPage />)} />
    <Route path="/dashboard" element={protectedPage(<DashboardPage />)} />
    <Route path="/calendar" element={protectedPage(<CalendarPage />)} />
    <Route path="/attendance" element={protectedPage(<AttendancePage />)} />
    <Route path="/settings" element={protectedPage(<SettingsPage />)} />
    <Route path="/manager" element={<Navigate to="/manager/events" replace />} />
    <Route path="/manager/events" element={managerPage(<ManagerEventsPage />)} />
    <Route path="/manager/calendar" element={managerPage(<CalendarPage />)} />
    <Route path="/manager/attendance" element={managerPage(<AttendancePage />)} />
    <Route path="/manager/adjustments" element={managerPage(<ManagerAdjustmentsPage />)} />
    <Route path="/manager/reports" element={managerPage(<ReportsPage />)} />
    <Route path="/reports" element={managerPage(<ReportsPage />)} />
    <Route path="/financeiro" element={financePage(<FinancePage />)} />
    <Route path="/produtos" element={financePage(<ProductsPage />)} />
    <Route path="/admin" element={adminPage(<AdminPage />)} />
    <Route path="/admin/registrations" element={adminPage(<RegistrationsPage />)} />
    <Route path="/admin/registrations/:id" element={adminPage(<RegistrationDetailPage />)} />
    <Route path="/admin/users" element={adminPage(<UsersPage />)} />
    <Route path="/admin/calendar" element={adminPage(<CalendarPage />)} />
    <Route path="/admin/events" element={adminPage(<ManagerEventsPage />)} />
    <Route path="/admin/adjustments" element={adminPage(<ManagerAdjustmentsPage />)} />
    <Route path="/admin/reports" element={adminPage(<ReportsPage />)} />
    <Route path="/admin/financeiro" element={financePage(<FinancePage />)} />
    <Route path="/admin/produtos" element={financePage(<ProductsPage />)} />
    <Route path="/admin/access" element={adminPage(<AdminAccessPage />)} />
    <Route path="/admin/settings" element={adminPage(<AdminSettingsPage />)} />
    <Route path="*" element={<Navigate to="/login" replace />} />
  </Routes>;
}
