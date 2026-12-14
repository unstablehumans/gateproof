import { createRoot } from "react-dom/client";
import { Offline } from "./report/Offline";
import "./main.css";

const root = document.getElementById("root");
if (root)
  createRoot(root).render(
    <Offline data={document.getElementById("report")?.textContent ?? ""} />,
  );
