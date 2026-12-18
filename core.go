package main

// core.go — Tipping and Etiquette Guide domain core (pure, testable).
import (
	"fmt"
	"math"
	"sort"
)

type Notes struct {
	Dos   []string `json:"dos"`
	Donts []string `json:"donts"`
}

type Country struct {
	Tips            map[string]float64
	Low, High       float64
	ServiceIncluded bool
	Notes           map[string]Notes
}

var countries = map[string]Country{
	"US": {Tips: map[string]float64{"restaurant": 18, "cafe": 15, "taxi": 15, "hotel": 10, "tour": 15}, Low: 15, High: 22, ServiceIncluded: false, Notes: map[string]Notes{
			"en": {Dos: []string{"Tip on the pre-tax total if you prefer, but most tip on the full bill.", "Leave hotel housekeeping tip daily, in cash, with a thank-you note."}, Donts: []string{"Do not skip the tip for slow kitchen issues — tell the manager instead.", "Do not assume service is included; it almost never is."}},
			"pt": {Dos: []string{"Gorjeta sobre o total sem imposto é aceita, mas a maioria calcula sobre a conta cheia.", "Deixe gorjeta diária para a camareira, em dinheiro, com um bilhete de agradecimento."}, Donts: []string{"Não pule a gorjeta por problema da cozinha — fale com o gerente.", "Não assuma serviço incluído; quase nunca está."}},
			"es": {Dos: []string{"La propina sobre el total sin impuesto es aceptada, pero la mayoría calcula sobre la cuenta completa.", "Deja propina diaria para limpieza, en efectivo, con una nota de agradecimiento."}, Donts: []string{"No omitas la propina por problemas de cocina — habla con el gerente.", "No asumas servicio incluido; casi nunca lo está."}},
		}},
	"BR": {Tips: map[string]float64{"restaurant": 10, "cafe": 10, "taxi": 5, "hotel": 5, "tour": 10}, Low: 0, High: 10, ServiceIncluded: true, Notes: map[string]Notes{
			"en": {Dos: []string{"The 10% service charge on the bill is customary and optional by law.", "Round up taxi fares and thank the driver by name if shown."}, Donts: []string{"Do not double-tip without checking if service is already on the bill.", "Do not hand cash to staff in a way that embarrasses them."}},
			"pt": {Dos: []string{"Os 10% de serviço na conta são costume e opcionais por lei.", "Arredonde a corrida do táxi e agradeça ao motorista."}, Donts: []string{"Não dê gorjeta em dobro sem conferir se o serviço já está na conta.", "Não entregue dinheiro de forma que constranja o funcionário."}},
			"es": {Dos: []string{"El 10% de servicio en la cuenta es costumbre y opcional por ley.", "Redondea la tarifa del taxi y agradece al conductor."}, Donts: []string{"No des doble propina sin revisar si el servicio ya está en la cuenta.", "No entregues efectivo de forma que avergüence al personal."}},
		}},
	"FR": {Tips: map[string]float64{"restaurant": 5, "cafe": 5, "taxi": 5, "hotel": 5, "tour": 5}, Low: 0, High: 10, ServiceIncluded: true, Notes: map[string]Notes{
			"en": {Dos: []string{"Service is included by law ('service compris'); round up or leave small coins for good service.", "Greet with 'bonjour' before any request — it changes the whole interaction."}, Donts: []string{"Do not leave a large US-style tip; it reads as showing off.", "Do not snap fingers or wave money to call staff."}},
			"pt": {Dos: []string{"Serviço incluído por lei ('service compris'); arredonde ou deixe moedas por bom serviço.", "Cumprimente com 'bonjour' antes de qualquer pedido — muda toda a interação."}, Donts: []string{"Não deixe gorjeta grande estilo EUA; parece ostentação.", "Não estale dedos nem acene dinheiro para chamar o garçom."}},
			"es": {Dos: []string{"Servicio incluido por ley ('service compris'); redondea o deja monedas por buen servicio.", "Saluda con 'bonjour' antes de cualquier pedido — cambia toda la interacción."}, Donts: []string{"No dejes una propina grande estilo EE. UU.; parece ostentación.", "No chasquees dedos ni agites dinero para llamar al personal."}},
		}},
	"JP": {Tips: map[string]float64{"restaurant": 0, "cafe": 0, "taxi": 0, "hotel": 0, "tour": 0}, Low: 0, High: 0, ServiceIncluded: false, Notes: map[string]Notes{
			"en": {Dos: []string{"Excellent service is the standard and already paid for — a sincere thank-you is the tip.", "If you must gift, present money in a clean envelope with both hands."}, Donts: []string{"Do not leave cash on the table; staff may chase you to return it.", "Do not tip taxi drivers — pay the exact meter fare."}},
			"pt": {Dos: []string{"Serviço excelente é o padrão e já está pago — um agradecimento sincero é a gorjeta.", "Se for presentear, entregue dinheiro em envelope limpo, com as duas mãos."}, Donts: []string{"Não deixe dinheiro na mesa; podem correr atrás para devolver.", "Não dê gorjeta a taxista — pague o valor exato do taxímetro."}},
			"es": {Dos: []string{"El servicio excelente es el estándar y ya está pagado — un agradecimiento sincero es la propina.", "Si debes regalar, entrega el dinero en un sobre limpio con ambas manos."}, Donts: []string{"No dejes efectivo en la mesa; pueden perseguirte para devolverlo.", "No des propina a taxistas — paga la tarifa exacta del taxímetro."}},
		}},
	"MX": {Tips: map[string]float64{"restaurant": 12, "cafe": 10, "taxi": 5, "hotel": 8, "tour": 12}, Low: 10, High: 15, ServiceIncluded: false, Notes: map[string]Notes{
			"en": {Dos: []string{"Tip in cash when possible so it reaches the server directly.", "Small coins for baggers and parking helpers are customary."}, Donts: []string{"Do not assume card tips reach staff; ask or use cash.", "Do not ignore the 'propina' line — check if already added."}},
			"pt": {Dos: []string{"Dê gorjeta em dinheiro quando possível, para chegar direto ao garçom.", "Moedinhas para empacotadores e flanelinhas são costume."}, Donts: []string{"Não assuma que gorjeta no cartão chega à equipe; pergunte ou use dinheiro.", "Não ignore a linha 'propina' — confira se já foi adicionada."}},
			"es": {Dos: []string{"Da la propina en efectivo cuando puedas para que llegue directo al mesero.", "Monedas para empacadores y viene-viene son costumbre."}, Donts: []string{"No asumas que la propina con tarjeta llega al personal; pregunta o usa efectivo.", "No ignores la línea 'propina' — revisa si ya está agregada."}},
		}},
	"DE": {Tips: map[string]float64{"restaurant": 7, "cafe": 5, "taxi": 5, "hotel": 5, "tour": 7}, Low: 5, High: 10, ServiceIncluded: true, Notes: map[string]Notes{
			"en": {Dos: []string{"Round up to a neat total and say the total amount when paying ('stimmt so').", "Tip in cash even when paying the bill by card."}, Donts: []string{"Do not leave coins on the table as the tip; hand it over verbally.", "Do not expect free water refills — order still water explicitly."}},
			"pt": {Dos: []string{"Arredonde para um total redondo e diga o valor total ao pagar ('stimmt so').", "Gorjeta em dinheiro mesmo pagando a conta no cartão."}, Donts: []string{"Não deixe moedas na mesa como gorjeta; entregue verbalmente.", "Não espere água grátis — peça água sem gás explicitamente."}},
			"es": {Dos: []string{"Redondea a un total limpio y di el importe total al pagar ('stimmt so').", "Propina en efectivo aunque pagues la cuenta con tarjeta."}, Donts: []string{"No dejes monedas en la mesa como propina; entrégala verbalmente.", "No esperes agua gratis — pide agua sin gas explícitamente."}},
		}},
	"IT": {Tips: map[string]float64{"restaurant": 5, "cafe": 5, "taxi": 5, "hotel": 5, "tour": 8}, Low: 0, High: 10, ServiceIncluded: true, Notes: map[string]Notes{
			"en": {Dos: []string{"Check for 'coperto' (cover charge) and 'servizio' before adding anything.", "Leave small cash on the table for genuinely good service."}, Donts: []string{"Do not tip on top of a full service charge unless service was exceptional.", "Do not order cappuccino after a meal if you want to blend in."}},
			"pt": {Dos: []string{"Confira 'coperto' (couvert) e 'servizio' antes de adicionar algo.", "Deixe um trocado na mesa por serviço realmente bom."}, Donts: []string{"Não dê gorjeta sobre taxa de serviço cheia, salvo serviço excepcional.", "Não peça cappuccino depois da refeição se quiser passar despercebido."}},
			"es": {Dos: []string{"Revisa 'coperto' (cubierto) y 'servizio' antes de añadir algo.", "Deja algo de efectivo en la mesa por un servicio realmente bueno."}, Donts: []string{"No des propina sobre un cargo de servicio completo salvo servicio excepcional.", "No pidas capuchino después de comer si quieres pasar desapercibido."}},
		}},
	"ES": {Tips: map[string]float64{"restaurant": 7, "cafe": 5, "taxi": 5, "hotel": 5, "tour": 8}, Low: 5, High: 10, ServiceIncluded: true, Notes: map[string]Notes{
			"en": {Dos: []string{"Locals leave small change or round up; 5-10% marks great service.", "At the bar, leaving a few coins on the saucer is the classic gesture."}, Donts: []string{"Do not feel obliged to tip 15-20%; it is not the local norm.", "Do not rush the meal — lingering is part of the etiquette."}},
			"pt": {Dos: []string{"Locais deixam troco ou arredondam; 5–10% marca ótimo serviço.", "No balcão, deixar moedas no pires é o gesto clássico."}, Donts: []string{"Não se sinta obrigado a dar 15–20%; não é a norma local.", "Não apresse a refeição — ficar à mesa faz parte da etiqueta."}},
			"es": {Dos: []string{"Los locales dejan el cambio o redondean; 5–10% marca un gran servicio.", "En la barra, dejar monedas en el platillo es el gesto clásico."}, Donts: []string{"No te sientas obligado a dar 15–20%; no es la norma local.", "No apresures la comida — quedarse en la mesa es parte de la etiqueta."}},
		}},
}

type GuideInput struct {
	Country   string  `json:"country"`
	Situation string  `json:"situation"`
	Bill      float64 `json:"bill"`
	Quality   string  `json:"quality"`
	Lang      string  `json:"lang"`
}

type ChartBar struct {
	Label string  `json:"label"`
	Value float64 `json:"value"`
}

type Analysis struct {
	Country         string     `json:"country"`
	Situation       string     `json:"situation"`
	Bill            float64    `json:"bill"`
	TipPct          float64    `json:"tipPct"`
	TipAmount       float64    `json:"tipAmount"`
	Total           float64    `json:"total"`
	RoundedTotal    float64    `json:"roundedTotal"`
	RangeLow        float64    `json:"rangeLow"`
	RangeHigh       float64    `json:"rangeHigh"`
	ServiceIncluded bool       `json:"serviceIncluded"`
	Dos             []string   `json:"dos"`
	Donts           []string   `json:"donts"`
	Chart           []ChartBar `json:"chart"`
}

func round2(x float64) float64 { return math.Round(x*100) / 100 }

func Guide(in GuideInput) (Analysis, error) {
	c, ok := countries[in.Country]
	if !ok {
		return Analysis{}, fmt.Errorf("unknown country %q", in.Country)
	}
	base, ok := c.Tips[in.Situation]
	if !ok {
		return Analysis{}, fmt.Errorf("unknown situation %q", in.Situation)
	}
	if in.Bill < 0 {
		return Analysis{}, fmt.Errorf("bill must be >= 0")
	}
	adjust := map[string]float64{"poor": -5, "ok": 0, "good": 2, "great": 5}
	adj, ok := adjust[in.Quality]
	if in.Quality == "" {
		adj, ok = 0, true
	}
	if !ok {
		return Analysis{}, fmt.Errorf("unknown quality %q", in.Quality)
	}
	pct := base + adj
	if base == 0 {
		pct = 0 // no-tip cultures stay no-tip at any quality
	}
	if pct < 0 {
		pct = 0
	}
	lang := in.Lang
	notes, ok := c.Notes[lang]
	if !ok {
		notes = c.Notes["en"]
	}
	tip := round2(in.Bill * pct / 100)
	total := round2(in.Bill + tip)
	rounded := math.Ceil(total)
	if total == math.Trunc(total) {
		rounded = total
	}
	codes := make([]string, 0, len(countries))
	for code := range countries {
		codes = append(codes, code)
	}
	sort.Strings(codes)
	chart := make([]ChartBar, 0, len(codes))
	for _, code := range codes {
		chart = append(chart, ChartBar{Label: code + " " + in.Situation, Value: countries[code].Tips[in.Situation]})
	}
	return Analysis{
		Country: in.Country, Situation: in.Situation, Bill: in.Bill,
		TipPct: pct, TipAmount: tip, Total: total, RoundedTotal: rounded,
		RangeLow: c.Low, RangeHigh: c.High, ServiceIncluded: c.ServiceIncluded,
		Dos: notes.Dos, Donts: notes.Donts, Chart: chart,
	}, nil
}

func DemoAnalysis() Analysis {
	a, _ := Guide(GuideInput{Country: "US", Situation: "restaurant", Bill: 86, Quality: "ok", Lang: "en"})
	return a
}

func DemoSummary(lang string) string {
	head := map[string]string{"en": "Tipping and Etiquette Guide", "pt": "Guia de Gorjetas e Etiqueta",
		"es": "Guía de Propinas y Etiqueta"}[lang]
	if head == "" {
		head = "Tipping and Etiquette Guide"
	}
	d := DemoAnalysis()
	return fmt.Sprintf("ARA 1888 %s — demo (2026-12-18)\ncountry=%s situation=%s bill=%g tip=%g%% amount=%.2f total=%.2f",
		head, d.Country, d.Situation, d.Bill, d.TipPct, d.TipAmount, d.Total)
}
