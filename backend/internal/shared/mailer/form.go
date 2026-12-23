package mailer

import (
	"fmt"
	"html"
)

// FormNotifier envia les notificacions per email del mòdul form.
type FormNotifier interface {
	SendFormResponseNotification(to, coachName, lang, formTitle, respondentName, respondentEmail, responsesURL string)
}

func (m *SMTPMailer) SendFormResponseNotification(to, coachName, lang, formTitle, respondentName, respondentEmail, responsesURL string) {
	subject, body := buildFormResponseEmail(coachName, lang, formTitle, respondentName, respondentEmail, responsesURL)
	m.sendAsync(to, subject, body)
}

func buildFormResponseEmail(coachName, lang, formTitle, respondentName, respondentEmail, responsesURL string) (string, string) {
	safeCoach := html.EscapeString(coachName)
	safeTitle := html.EscapeString(formTitle)
	safeRespName := html.EscapeString(respondentName)
	safeRespEmail := html.EscapeString(respondentEmail)
	safeURL := html.EscapeString(responsesURL)

	switch lang {
	case "es":
		return fmt.Sprintf("Nueva respuesta en «%s»", formTitle),
			fmt.Sprintf(
				`<p>Hola %s,</p><p>Se ha recibido una nueva respuesta en el formulario <strong>%s</strong>.</p><p><strong>Persona:</strong> %s (%s)</p><p>Consulta la respuesta aquí: <a href="%s">%s</a></p>`,
				safeCoach, safeTitle, safeRespName, safeRespEmail, safeURL, safeURL,
			)
	case "en":
		return fmt.Sprintf("New response in “%s”", formTitle),
			fmt.Sprintf(
				`<p>Hello %s,</p><p>A new response has been submitted to the form <strong>%s</strong>.</p><p><strong>Respondent:</strong> %s (%s)</p><p>View the response here: <a href="%s">%s</a></p>`,
				safeCoach, safeTitle, safeRespName, safeRespEmail, safeURL, safeURL,
			)
	default:
		return fmt.Sprintf("Nova resposta a «%s»", formTitle),
			fmt.Sprintf(
				`<p>Hola %s,</p><p>S'ha rebut una nova resposta al formulari <strong>%s</strong>.</p><p><strong>Persona:</strong> %s (%s)</p><p>Consulta la resposta aquí: <a href="%s">%s</a></p>`,
				safeCoach, safeTitle, safeRespName, safeRespEmail, safeURL, safeURL,
			)
	}
}
