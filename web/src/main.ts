import { createApp } from "vue";
import { createPinia } from "pinia";
import App from "./App.vue";
import "./style.css";
if (location.pathname === "/admin") {
  import("./views/Admin.vue").then(({ default: Admin }) =>
    createApp(Admin).mount("#app"),
  );
} else createApp(App).use(createPinia()).mount("#app");
