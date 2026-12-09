import { createRoot } from "react-dom/client";
import { HashRouter } from "react-router-dom";
import "@fontsource-variable/inter";
import "../styles/globals.css";
import "./font.css";
import App from "./App";
import { Toaster } from "@/components/base/toast/toast";
import { AuthProvider } from "./lib/auth";

createRoot(document.getElementById("root")!).render(
  <HashRouter>
    <AuthProvider>
      <App />
      <Toaster />
    </AuthProvider>
  </HashRouter>,
);
