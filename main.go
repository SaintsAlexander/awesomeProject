package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/webview/webview"
)

const htmlForm = `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Обновление лида</title>
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <style>
        body {
            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
            padding: 40px;
            background: #f4f6f9;
            color: #333;
            max-width: 500px;
            margin: 0 auto;
        }
        h2 {
            color: #2c3e50;
            text-align: center;
        }
        input {
            width: 100%;
            padding: 10px;
            margin: 8px 0;
            border: 1px solid #ccc;
            border-radius: 6px;
            box-sizing: border-box;
        }
        button {
            margin-top: 20px;
            padding: 12px;
            width: 100%;
            background: #007cba;
            color: white;
            border: none;
            border-radius: 6px;
            font-size: 16px;
            cursor: pointer;
        }
        button:hover {
            background: #005a87;
        }
        .result {
            margin-top: 20px;
            padding: 15px;
            background: #e8f4fd;
            border-radius: 6px;
            white-space: pre-line;
            font-family: monospace;
            font-size: 14px;
        }
    </style>
</head>
<body>
    <h2>🔧 Обновление лида</h2>
    <form id="leadForm">
        <input type="text" id="webhook" placeholder="Webhook URL" required>
        <input type="text" id="leadId" placeholder="ID лида" required>
        <input type="text" id="title" placeholder="Заголовок (TITLE)" required>
        <input type="text" id="utmSource" placeholder="UTM Source" required>
        <input type="text" id="utmMedium" placeholder="UTM Medium" required>
        <input type="text" id="utmCampaign" placeholder="UTM Campaign" required>
        <input type="text" id="responsible" placeholder="Ответственный ID (необязательно)">
        <button type="submit">Отправить</button>
    </form>
    <div id="result" class="result" style="display:none;"></div>

    <script>
        function send(data) {
            // Вызовем Go-функцию через window.external.invoke
            window.external.invoke(JSON.stringify(data));
        }

        document.getElementById("leadForm").onsubmit = function(e) {
            e.preventDefault();
            const webhook = document.getElementById("webhook").value;
            const leadId = document.getElementById("leadId").value;
            const title = document.getElementById("title").value;
            const utmSource = document.getElementById("utmSource").value;
            const utmMedium = document.getElementById("utmMedium").value;
            const utmCampaign = document.getElementById("utmCampaign").value;
            const responsible = document.getElementById("responsible").value;

            send({
                action: "submit",
                data: {
                    url: webhook,
                    payload: {
                        id: leadId,
                        fields: {
                            TITLE: title,
                            UTM_SOURCE: utmSource,
                            UTM_MEDIUM: utmMedium,
                            UTM_CAMPAIGN: utmCampaign,
                            ...(responsible && { ASSIGNED_BY_ID: responsible })
                        }
                    }
                }
            });
        }

        function showResult(result) {
            const el = document.getElementById("result");
            el.textContent = result;
            el.style.display = "block";
        }
    </script>
</body>
</html>
`

func main() {
	debug := true
	w := webview.New(debug)
	defer w.Destroy()

	w.SetTitle("CRM Лид — Обновление")
	w.SetSize(550, 600, webview.HintNone)

	// Загружаем HTML
	w.Bind("showResult", func(result string) {
		w.Eval(fmt.Sprintf(`showResult(%q)`, result))
	})

	w.Navigate("data:text/html," + htmlForm)

	// Обрабатываем вызов из JS
	w.Dispatch(func() {
		for {
			var input string
			fmt.Print("Ожидание данных...\n") // Для отладки
			_, err := fmt.Scanln(&input)
			if err != nil {
				continue
			}

			// Парсим JSON от JS
			var req map[string]interface{}
			if err := json.Unmarshal([]byte(input), &req); err != nil {
				w.Dispatch(func() {
					w.Eval(fmt.Sprintf(`showResult("Ошибка: не удалось распарсить данные\\n%v")`, err.Error()))
				})
				continue
			}

			action := req["action"].(string)
			if action == "submit" {
				data := req["data"].(map[string]interface{})
				url := data["url"].(string)
				payload := data["payload"]

				jsonData, err := json.Marshal(payload)
				if err != nil {
					w.Dispatch(func() {
						w.Eval(fmt.Sprintf(`showResult("Ошибка: %v")`, "Кодирование JSON: "+err.Error()))
					})
					continue
				}

				resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
				if err != nil {
					w.Dispatch(func() {
						w.Eval(fmt.Sprintf(`showResult("Ошибка запроса: %v")`, err.Error()))
					})
					continue
				}
				defer resp.Body.Close()

				body, _ := io.ReadAll(resp.Body)
				result := fmt.Sprintf("Статус: %s\n\n%s", resp.Status, string(body))

				w.Dispatch(func() {
					w.Eval(fmt.Sprintf(`showResult(%q)`, result))
				})
			}
		}
	})

	// Запускаем
	w.Run()
}
