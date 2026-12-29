package main

import (
	"net/http"
	"strconv"

	"se-server/internal/signal"
)

// v5 serves the SE BCI-16 design notes and product image client-side.
// The legacy developer-download endpoints stay disabled.
const showKitDownloads = false

func (s *server) kitBrief(w http.ResponseWriter, r *http.Request) {
	en := r.URL.Query().Get("lang") == "en"
	body := kitBriefText(en)
	writeAttachment(w, "text/markdown; charset=utf-8", "SE-BCI-16.md", body)
}

func (s *server) kitSample(w http.ResponseWriter, r *http.Request) {
	hz := 10.0
	if v := r.URL.Query().Get("hz"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil && (f == 6 || f == 10 || f == 18) {
			hz = f
		}
	}
	writeAttachment(w, "text/csv; charset=utf-8",
		"SE-BCI-16-demo-"+strconv.FormatFloat(hz, 'g', -1, 64)+"Hz.csv",
		signal.SE16CSV(hz))
}

func (s *server) kitSource(w http.ResponseWriter, r *http.Request) {
	writeAttachment(w, "text/javascript; charset=utf-8", "SE-BCI-16-demo.js", signal.SE16Source)
}

func writeAttachment(w http.ResponseWriter, contentType, filename, body string) {
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	_, _ = w.Write([]byte(body))
}

func kitBriefText(en bool) string {
	lines := []string{
		"# SecondEvolution · SE BCI-16",
		"16 通道脑电阵列",
		"¥5,999",
		"硬件设计方案 · 实机性能待验证",
		"## 采集架构\n\n双 ADS1299，各 8 通道",
		"## 时序设计\n\n共用时钟与启动信号",
		"## ADC 标称位数\n\n24 bit",
		"## 电极结构\n\n织带内侧嵌入式干电极",
		"ADS1299 为拟选前端。24 bit 指芯片标称分辨率，整机有效位数、输入噪声和电极接触阻抗尚无实测数据。",
		"https://www.ti.com/product/ADS1299",
	}
	if en {
		lines = []string{
			"# SecondEvolution · SE BCI-16",
			"16-channel EEG array",
			"CNY 5,999",
			"Hardware design · Device performance unverified",
			"## Acquisition\n\n2 × ADS1299, 8 channels each",
			"## Timing\n\nShared clock and start signal",
			"## Nominal ADC depth\n\n24 bit",
			"## Contacts\n\nDry electrodes inset in the lining",
			"ADS1299 is the proposed front end. 24 bit denotes nominal converter resolution. System effective resolution, input noise and contact impedance remain unmeasured.",
			"https://www.ti.com/product/ADS1299",
		}
	}
	out := ""
	for i, line := range lines {
		if i > 0 {
			out += "\n\n"
		}
		out += line
	}
	return out
}
