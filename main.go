package main

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
)

var templates = template.Must(template.ParseGlob("templates/*.html"))

func render(w http.ResponseWriter, name string, data interface{}) {
	templates.ExecuteTemplate(w, name, data)
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	render(w, "home.html", nil)
}

// ----------- CALC 1 -----------
func calc1Handler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		render(w, "calc1.html", nil)
		return
	}

	r.ParseForm()

	// Отримання значень
	pL110KVOmegaVal, _ := strconv.ParseFloat(r.FormValue("pL110KVOmegaVal"), 64)
	t110KVOmegaVal, _ := strconv.ParseFloat(r.FormValue("t110KVOmegaVal"), 64)
	v110KVOmegaVal, _ := strconv.ParseFloat(r.FormValue("v110KVOmegaVal"), 64)
	v10KVOmegaVal, _ := strconv.ParseFloat(r.FormValue("v10KVOmegaVal"), 64)
	tiresOmegaVal, _ := strconv.ParseFloat(r.FormValue("tiresOmegaVal"), 64)

	pL110KVTviVal, _ := strconv.ParseFloat(r.FormValue("pL110KVTviVal"), 64)
	t110KVTviVal, _ := strconv.ParseFloat(r.FormValue("t110KVTviVal"), 64)
	v110KVTviVal, _ := strconv.ParseFloat(r.FormValue("v110KVTviVal"), 64)
	v10KVTviVal, _ := strconv.ParseFloat(r.FormValue("v10KVTviVal"), 64)
	tiresTviVal, _ := strconv.ParseFloat(r.FormValue("tiresTviVal"), 64)

	plannedKMaxVal, _ := strconv.ParseFloat(r.FormValue("plannedKMaxVal"), 64)

	// Формули
	omegaSumVal := pL110KVOmegaVal*10 + t110KVOmegaVal + v110KVOmegaVal + v10KVOmegaVal + 6*tiresOmegaVal

	tvosVal := (pL110KVTviVal*pL110KVOmegaVal +
		t110KVTviVal*t110KVOmegaVal +
		v110KVTviVal*v110KVOmegaVal +
		v10KVTviVal*v10KVOmegaVal +
		tiresTviVal*6*tiresOmegaVal) / omegaSumVal

	kaosVal := (omegaSumVal * tvosVal) / 8760
	kposVal := 1.2 * (plannedKMaxVal / 8760)

	dKOmega := 2 * omegaSumVal * (kaosVal + kposVal)
	dSOmega := dKOmega + v10KVOmegaVal

	result := fmt.Sprintf(`
Частота відмов одноколової системи = %.3f
Середня тривалість відновлення = %.3f
Коефіцієнт аварійного простою одноколової системи = %.3f
Коефіцієнт планового простою одноколової системи = %.3f
Частота відмов одночасно двох кіл двоколової системи = %.3f
Частота відмов двоколової системи з урахуванням секційного вимикача = %.3f
`,
		omegaSumVal,
		tvosVal,
		kaosVal*1e4,
		kposVal*1e4,
		dKOmega*1e4,
		dSOmega,
	)

	render(w, "result.html", result)
}

// ----------- CALC 2 -----------
func calc2Handler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		render(w, "calc2.html", nil)
		return
	}

	r.ParseForm()

	zperAVal, _ := strconv.ParseFloat(r.FormValue("zperAVal"), 64)
	zperPVal, _ := strconv.ParseFloat(r.FormValue("zperPVal"), 64)
	omegaVal, _ := strconv.ParseFloat(r.FormValue("omegaVal"), 64)
	tvVal, _ := strconv.ParseFloat(r.FormValue("tvVal"), 64)
	kpVal, _ := strconv.ParseFloat(r.FormValue("kpVal"), 64)
	pmVal, _ := strconv.ParseFloat(r.FormValue("pmVal"), 64)
	tmVal, _ := strconv.ParseFloat(r.FormValue("tmVal"), 64)

	// Формули
	wnedaVal := omegaVal * tvVal * pmVal * tmVal
	wnedpVal := kpVal * pmVal * tmVal
	zperVal := zperAVal*wnedaVal + zperPVal*wnedpVal

	result := fmt.Sprintf(`
Математичне сподівання аварійного недовідпущення електроенергії = %.2f
Математичне сподівання планового недовідпущення електроенергії = %.2f
Математичне сподівання збитків від переривання електропостачання = %.2f
`,
		wnedaVal,
		wnedpVal,
		zperVal,
	)

	render(w, "result.html", result)
}

func main() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/calc1", calc1Handler)
	http.HandleFunc("/calc2", calc2Handler)

	fmt.Println("Сервер запущено на http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
