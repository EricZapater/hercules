package mailer

import (
	"fmt"
	"html"
)

// AvailabilityNotifier envia els correus del mòdul availability.
type AvailabilityNotifier interface {
	SendAvailabilityManaged(to, name, lang, weekStart, calendarURL string)
	SendAvailabilityReminder(to, name, lang, weekStart, calendarURL string)
}

func (m *SMTPMailer) SendAvailabilityManaged(to, name, lang, weekStart, calendarURL string) {
	subject, body := buildAvailabilityEmail(false, name, lang, weekStart, calendarURL)
	m.sendAsync(to, subject, body)
}

func (m *SMTPMailer) SendAvailabilityReminder(to, name, lang, weekStart, calendarURL string) {
	subject, body := buildAvailabilityEmail(true, name, lang, weekStart, calendarURL)
	m.sendAsync(to, subject, body)
}

func buildAvailabilityEmail(reminder bool, name, lang, weekStart, url string) (string, string) {
	n, w, u := html.EscapeString(name), html.EscapeString(weekStart), html.EscapeString(url)
	type txt struct{ subj, line string }
	texts := map[string][2]txt{
		"ca": {
			{"La teva setmana ha estat planificada", "El teu entrenador ha planificat la setmana que comença el %s."},
			{"Recordatori: omple la teva disponibilitat", "Recorda omplir la teva disponibilitat per a la setmana que comença el %s."},
		},
		"es": {
			{"Tu semana ha sido planificada", "Tu entrenador ha planificado la semana que empieza el %s."},
			{"Recordatorio: rellena tu disponibilidad", "Recuerda rellenar tu disponibilidad para la semana que empieza el %s."},
		},
		"en": {
			{"Your week has been planned", "Your coach has planned the week starting %s."},
			{"Reminder: fill in your availability", "Please fill in your availability for the week starting %s."},
		},
	}
	set, ok := texts[lang]
	if !ok {
		set = texts["ca"]
	}
	t := set[0]
	if reminder {
		t = set[1]
	}
	return t.subj, fmt.Sprintf(`<p>%s,</p><p>`+t.line+`</p><p><a href="%s">%s</a></p>`, n, w, u, u)
}
