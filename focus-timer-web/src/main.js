import { createApp } from "vue";
import "./style.css";
import App from "./App.vue";
import ElementPlus from "element-plus";
import "element-plus/dist/index.css";
import axios from "axios";

// 创建axios实例并配置
const axiosInstance = axios.create({
	baseURL: "http://localhost:8080/api", // 后端API地址
	timeout: 5000,
});

const app = createApp(App);
// 方式1：提供全局axios（供Setup语法使用）
app.provide("$axios", axiosInstance);
// 方式2：挂载到全局（兼容选项式API）
app.config.globalProperties.$axios = axiosInstance;

app.use(ElementPlus);
app.mount("#app");
