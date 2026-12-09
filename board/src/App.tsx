import { Navigate, Route, Routes, useLocation } from "react-router-dom";
import type { ReactNode } from "react";
import { AppShell } from "./components/AppShell";
import { useAuth } from "./lib/auth";
import { getToken } from "./lib/api";
import { LoadingState } from "./components/ui";
import { LoginView } from "./views/Login";
import { DashboardView } from "./views/Dashboard";
import { PlansView } from "./views/Plans";
import { PlanDetailView } from "./views/PlanDetail";
import { PlanCompareView } from "./views/PlanCompare";
import { FlowsView } from "./views/Flows";
import { BoardsView } from "./views/Boards";
import { StdListView } from "./views/StdList";
import { StdEditView } from "./views/StdEdit";
import { AdminUsersView } from "./views/admin/Users";
import { AdminRolesView } from "./views/admin/Roles";
import { AdminBaseView } from "./views/admin/BaseData";
import { AdminAuditView } from "./views/admin/Audit";

function Protected({ children }: { children: ReactNode }) {
  const { user, loading } = useAuth();
  const location = useLocation();
  if (!getToken()) {
    return <Navigate to="/login" replace state={{ from: location.pathname + location.search }} />;
  }
  if (loading && !user) {
    return (
      <div className="flex min-h-dvh items-center justify-center bg-background-full">
        <LoadingState text="正在恢复登录状态…" />
      </div>
    );
  }
  return <>{children}</>;
}

export default function App() {
  return (
    <Routes>
      <Route path="/login" element={<LoginView />} />
      <Route
        element={
          <Protected>
            <AppShell />
          </Protected>
        }
      >
        <Route index element={<Navigate to="/dashboard" replace />} />
        <Route path="/dashboard" element={<DashboardView />} />
        <Route path="/plans" element={<PlansView />} />
        <Route path="/plans/:id" element={<PlanDetailView />} />
        <Route path="/plans/:id/flows" element={<FlowsView />} />
        <Route path="/plans/:id/compare" element={<PlanCompareView />} />
        <Route path="/flows" element={<FlowsView />} />
        <Route path="/boards" element={<BoardsView />} />
        <Route path="/std" element={<StdListView />} />
        <Route path="/std/:id" element={<StdEditView />} />
        <Route path="/admin/users" element={<AdminUsersView />} />
        <Route path="/admin/roles" element={<AdminRolesView />} />
        <Route path="/admin/base" element={<AdminBaseView />} />
        <Route path="/admin/audit" element={<AdminAuditView />} />
        <Route path="*" element={<Navigate to="/dashboard" replace />} />
      </Route>
    </Routes>
  );
}
