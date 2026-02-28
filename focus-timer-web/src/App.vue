<template>
	<div class="container">
		<h1 class="title">专注时段工具</h1>

		<!-- 计时面板 -->
		<el-card class="timer-card">
			<div class="timer-display">{{ formattedTime }}</div>
			<div class="btn-group">
				<el-button
					type="primary"
					@click="startFocus"
					:disabled="isFocusing"
				>
					开始专注
				</el-button>
				<el-button
					type="danger"
					@click="stopFocus"
					:disabled="!isFocusing"
				>
					停止专注
				</el-button>
			</div>
		</el-card>

		<!-- 今日统计 -->
		<el-card class="today-card">
			<h3>今日专注总时长</h3>
			<div class="today-total">{{ todayTotal.formatted || "0s" }}</div>
		</el-card>

		<!-- 历史记录 -->
		<el-card class="history-card">
			<h3>历史专注记录</h3>
			<el-table :data="historyList" border style="width: 100%">
				<el-table-column prop="date" label="日期" />
				<el-table-column prop="formatted_time" label="总时长" />
			</el-table>
		</el-card>
	</div>
</template>

<script setup>
import { ref, reactive, onMounted, onUnmounted, inject } from "vue";
import { ElMessage } from "element-plus";

// 核心修复：通过inject获取全局提供的axios实例
const $axios = inject("$axios");

// 计时相关
const isFocusing = ref(false); // 是否正在专注
const currentRecordId = ref(""); // 当前专注记录ID
const countdown = ref(0); // 倒计时（秒）
const formattedTime = ref("00:00:00"); // 格式化的计时时间
let timer = null; // 定时器

// 今日统计
const todayTotal = reactive({
	total_seconds: 0,
	formatted: "0s",
});

// 历史记录
const historyList = ref([]);

// 格式化秒数为 时:分:秒
const formatSeconds = (seconds) => {
	const h = Math.floor(seconds / 3600)
		.toString()
		.padStart(2, "0");
	const m = Math.floor((seconds % 3600) / 60)
		.toString()
		.padStart(2, "0");
	const s = (seconds % 60).toString().padStart(2, "0");
	return `${h}:${m}:${s}`;
};

// 开始专注
const startFocus = async () => {
	try {
		// 修复：使用inject获取的$axios实例
		const res = await $axios.post("/focus/start"); // res.data 会被 axios自动解析为 JSON 对象

		// axios 返回的 res 是一个完整的响应对象，包含多个属性，JSON内容仅在res.data中，典型结构如下
		// {
		// 	// HTTP状态码（如200、404）
		// 	status: 200,
		// 	// 状态文本
		// 	statusText: "OK",
		// 	// 响应头（包含Content-Type等）
		// 	headers: { "content-type": "application/json; charset=utf-8" },
		// 	// 解析后的JSON对象（核心！你要的业务数据都在这里）
		// 	data: {
		// 		code: 200,
		// 		msg: "开始专注成功",
		// 		data: { id: 1, start_time: "2026-02-27 10:00:00", ... }
		// 	},
		// 	// 其他属性（如config、request等）
		// }

		if (res.data.code === 200) {
			isFocusing.value = true;
			currentRecordId.value = res.data.data.id;
			countdown.value = 0;
			// 启动定时器
			timer = setInterval(() => {
				countdown.value++; // 如果countdown是响应数据的话，是不是不用formattedTime也会刷新页面？不是，必须单独设置formattedTime变量。
				formattedTime.value = formatSeconds(countdown.value);
			}, 1000);
			ElMessage.success("开始专注！");
		}
	} catch (err) {
		ElMessage.error("开始专注失败：" + (err.message || "网络错误"));
	}
};

// 停止专注
const stopFocus = async () => {
	if (!currentRecordId.value) return;
	try {
		const res = await $axios.post(`/focus/stop/${currentRecordId.value}`);
		if (res.data.code === 200) {
			isFocusing.value = false;
			clearInterval(timer);
			timer = null;
			// 更新今日总时长
			getTodayTotal();
			ElMessage.success("已停止专注，时长已计入今日统计");
		}
	} catch (err) {
		ElMessage.error("停止专注失败：" + (err.message || "网络错误"));
	}
};

// 获取今日总时长
const getTodayTotal = async () => {
	try {
		const res = await $axios.get("/focus/today");
		if (res.data.code === 200) {
			todayTotal.total_seconds = res.data.data.total_seconds;
			todayTotal.formatted = res.data.data.formatted;
		}
	} catch (err) {
		ElMessage.error("获取今日时长失败：" + (err.message || "网络错误"));
	}
};

// 获取历史记录
const getHistory = async () => {
	try {
		const res = await $axios.get("/focus/history");
		if (res.data.code === 200) {
			historyList.value = res.data.data;
		}
	} catch (err) {
		ElMessage.error("获取历史记录失败：" + (err.message || "网络错误"));
	}
};

// 页面挂载时加载数据
onMounted(() => {
	getTodayTotal();
	getHistory();
});

// 页面卸载时清除定时器3
onUnmounted(() => {
	if (timer) clearInterval(timer);
});
</script>

<style scoped>
.container {
	max-width: 800px;
	margin: 20px auto;
	padding: 0 20px;
}
.title {
	text-align: center;
	margin-bottom: 30px;
	color: #303133;
}
.timer-card,
.today-card,
.history-card {
	margin-bottom: 20px;
}
.timer-display {
	font-size: 48px;
	text-align: center;
	margin: 20px 0;
	color: #409eff;
}
.btn-group {
	display: flex;
	justify-content: center;
	gap: 20px;
}
.today-total {
	font-size: 24px;
	text-align: center;
	margin: 10px 0;
	color: #67c23a;
}
.history-card {
	overflow-x: auto;
}
</style>
