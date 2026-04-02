package main

import (
	"fmt"
	"html/template"
	"math"
	"net/http"
	"strconv"
)

type SolarResults struct {
	HasResults bool
	Before     ForecastStats
	After      ForecastStats
}

type ForecastStats struct {
	Sigma        float64
	EnergyShare  float64
	Profit       float64
	Penalty      float64
	FinalRevenue float64
}

const htmlTemplate = `
<!DOCTYPE html>
<html lang="uk">
<head>
    <meta charset="UTF-8">
    <title>СЕС Калькулятор | ПР3</title>
    <style>
        :root {
            --primary: #4f46e5;
            --bg: #f8fafc;
            --card-bg: #ffffff;
            --text: #1e293b;
            --accent: #6366f1;
        }
        body { font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; background-color: var(--bg); color: var(--text); line-height: 1.6; margin: 0; padding: 20px; }
        .container { max-width: 900px; margin: 0 auto; }
        .card { background: var(--card-bg); padding: 30px; border-radius: 12px; box-shadow: 0 4px 6px -1px rgba(0,0,0,0.1); margin-bottom: 30px; }
        h1 { text-align: center; color: var(--primary); margin-bottom: 40px; }
        h2 { border-bottom: 2px solid var(--bg); padding-bottom: 10px; color: var(--primary); margin-top: 0; }
        .grid-form { display: grid; grid-template-columns: repeat(auto-fit, minmax(250px, 1fr)); gap: 20px; margin-bottom: 25px; }
        .input-group { display: flex; flex-direction: column; }
        label { font-size: 0.9rem; font-weight: 600; margin-bottom: 5px; }
        input { padding: 10px 12px; border: 1px solid #cbd5e1; border-radius: 6px; font-size: 1rem; }
        button { background: var(--primary); color: white; border: none; padding: 14px; border-radius: 6px; cursor: pointer; font-weight: bold; transition: background 0.3s; width: 100%; font-size: 1rem; }
        button:hover { background: var(--accent); }
        .result-box { background: #f1f5f9; padding: 25px; border-radius: 8px; border-left: 5px solid var(--primary); margin-top: 20px; }
        .comparison-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 20px; margin-top: 15px; }
        .stat-card { background: white; padding: 15px; border-radius: 8px; border: 1px solid #e2e8f0; }
        .res-row { display: flex; justify-content: space-between; padding: 4px 0; font-size: 0.95rem; }
        .val { font-weight: bold; color: var(--primary); }
        .highlight { font-size: 1.1rem; border-top: 1px solid #eee; margin-top: 10px; padding-top: 10px; }
    </style>
</head>
<body>
    <div class="container">
        <h1>Прогнозування прибутку СЕС</h1>

        <div class="card">
            <h2>Вхідні параметри станції</h2>
            <form method="POST" action="/calculate">
                <div class="grid-form">
                    <div class="input-group"><label>Середньодобова потужність (МВт)</label><input type="number" step="any" name="pc" value="5"></div>
                    <div class="input-group"><label>Початкове відхилення σ₁ (МВт)</label><input type="number" step="any" name="sig1" value="1"></div>
                    <div class="input-group"><label>Оптимізоване відхилення σ₂ (МВт)</label><input type="number" step="any" name="sig2" value="0.25"></div>
                    <div class="input-group"><label>Вартість енергії (грн/кВт·год)</label><input type="number" step="any" name="price" value="7"></div>
                    <div class="input-group"><label>Допустима похибка прогнозу (%)</label><input type="number" step="any" name="err" value="5"></div>
                </div>
                <button type="submit">Розрахувати фінансовий ефект</button>
            </form>

            {{if .HasResults}}
            <div class="result-box">
                <h3>Порівняльний аналіз систем прогнозування:</h3>
                <div class="comparison-grid">
                    <!-- До вдосконалення -->
                    <div class="stat-card">
                        <span style="font-weight:bold; color:#64748b">СТАНДАРТНА СИСТЕМА (σ={{.Before.Sigma}})</span>
                        <div class="res-row"><span>Енергія без небалансів:</span> <span class="val">{{printf "%.0f" .Before.EnergyShare}}%</span></div>
                        <div class="res-row"><span>Потенційний прибуток:</span> <span class="val">{{printf "%.1f" .Before.Profit}} тис.</span></div>
                        <div class="res-row"><span>Штраф за небаланси:</span> <span class="val" style="color:#ef4444">{{printf "%.1f" .Before.Penalty}} тис.</span></div>
                        <div class="res-row highlight"><span>Чистий прибуток:</span> <span class="val">{{printf "%.1f" .Before.FinalRevenue}} тис. грн</span></div>
                    </div>

                    <!-- Після вдосконалення -->
                    <div class="stat-card">
                        <span style="font-weight:bold; color:var(--primary)">ОПТИМІЗОВАНА СИСТЕМА (σ={{.After.Sigma}})</span>
                        <div class="res-row"><span>Енергія без небалансів:</span> <span class="val">{{printf "%.0f" .After.EnergyShare}}%</span></div>
                        <div class="res-row"><span>Потенційний прибуток:</span> <span class="val">{{printf "%.1f" .After.Profit}} тис.</span></div>
                        <div class="res-row"><span>Штраф за небаланси:</span> <span class="val" style="color:#ef4444">{{printf "%.1f" .After.Penalty}} тис.</span></div>
                        <div class="res-row highlight"><span>Чистий прибуток:</span> <span class="val">{{printf "%.1f" .After.FinalRevenue}} тис. грн</span></div>
                    </div>
                </div>
            </div>
            {{end}}
        </div>
    </div>
</body>
</html>
`

// Функція нормального розподілу (CDF)
func normalCDF(x, mu, sigma float64) float64 {
	return 0.5 * (1 + math.Erf((x-mu)/(sigma*math.Sqrt2)))
}

func getF(r *http.Request, key string) float64 {
	val, _ := strconv.ParseFloat(r.FormValue(key), 64)
	return val
}

func calculateStats(pc, sigma, price, delta float64) ForecastStats {
	lower := pc - delta
	upper := pc + delta

	// Обчислення частки енергії в межах допуску
	share := normalCDF(upper, pc, sigma) - normalCDF(lower, pc, sigma)

	// В методичці результати часто округлюють до сотих для демонстрації
	shareFormatted := math.Round(share*100) / 100

	profit := pc * 24 * shareFormatted * price
	penalty := pc * 24 * (1 - shareFormatted) * price

	return ForecastStats{
		Sigma:        sigma,
		EnergyShare:  shareFormatted * 100,
		Profit:       profit,
		Penalty:      penalty,
		FinalRevenue: profit - penalty,
	}
}

func mainHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		t := template.Must(template.New("main").Parse(htmlTemplate))
		t.Execute(w, SolarResults{})
		return
	}

	r.ParseForm()
	pc := getF(r, "pc")
	sig1 := getF(r, "sig1")
	sig2 := getF(r, "sig2")
	price := getF(r, "price")
	errP := getF(r, "err")

	delta := pc * (errP / 100)

	results := SolarResults{
		HasResults: true,
		Before:     calculateStats(pc, sig1, price, delta),
		After:      calculateStats(pc, sig2, price, delta),
	}

	t := template.Must(template.New("main").Parse(htmlTemplate))
	t.Execute(w, results)
}

func main() {
	http.HandleFunc("/", mainHandler)
	http.HandleFunc("/calculate", mainHandler)
	fmt.Println("Сервер аналітики СЕС запущено: http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
