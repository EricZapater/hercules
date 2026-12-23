package form

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// sanitizeCSVCell neutralitza possibles atacs de CSV Formula Injection (OWASP).
func sanitizeCSVCell(val string) string {
	if val == "" {
		return ""
	}
	first := val[0]
	if first == '=' || first == '+' || first == '-' || first == '@' || first == '\t' || first == '\r' || first == '\n' || first == '|' {
		return "'" + val
	}
	trimmed := strings.TrimLeft(val, " \t\r\n")
	if trimmed != "" {
		tf := trimmed[0]
		if tf == '=' || tf == '+' || tf == '-' || tf == '@' || tf == '|' {
			return "'" + val
		}
	}
	return val
}

func formatAnswerForCSV(val any) string {
	if val == nil {
		return ""
	}
	switch v := val.(type) {
	case string:
		return v
	case bool:
		if v {
			return "true"
		}
		return "false"
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case int:
		return strconv.Itoa(v)
	case []string:
		return strings.Join(v, ", ")
	case []any:
		parts := make([]string, 0, len(v))
		for _, item := range v {
			parts = append(parts, fmt.Sprint(item))
		}
		return strings.Join(parts, ", ")
	default:
		return fmt.Sprint(v)
	}
}

// BuildResponsesCSV genera un fitxer CSV UTF-8 amb BOM, escapat RFC 4180 i protecció contra formula injection.
func BuildResponsesCSV(questions []FormQuestion, responses []ResponseRecord, coachNames map[string]string) ([]byte, error) {
	var buf bytes.Buffer
	if err := WriteResponsesCSV(&buf, questions, responses, coachNames); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// WriteResponsesCSV escriu el CSV en streaming cap a dst.
func WriteResponsesCSV(dst io.Writer, questions []FormQuestion, responses []ResponseRecord, coachNames map[string]string) error {
	// BOM UTF-8 per a compatibilitat amb Excel.
	if _, err := dst.Write([]byte{0xEF, 0xBB, 0xBF}); err != nil {
		return err
	}

	w := csv.NewWriter(dst)

	headers := []string{
		"data_enviament",
		"estat",
		"nom",
		"cognoms",
		"email",
		"entrenador_assignat",
		"atleta_id",
		"notes_internes",
	}
	for _, q := range questions {
		headers = append(headers, sanitizeCSVCell(q.Pregunta))
	}
	if err := w.Write(headers); err != nil {
		return err
	}

	for _, r := range responses {
		coachName := ""
		if r.AssignedCoachID != nil && *r.AssignedCoachID != "" {
			coachName = coachNames[*r.AssignedCoachID]
		}
		athleteID := ""
		if r.AthleteID != nil {
			athleteID = *r.AthleteID
		}
		row := []string{
			r.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
			sanitizeCSVCell(r.Estat),
			sanitizeCSVCell(r.Nom),
			sanitizeCSVCell(r.Cognoms),
			sanitizeCSVCell(r.Email),
			sanitizeCSVCell(coachName),
			sanitizeCSVCell(athleteID),
			sanitizeCSVCell(r.NotesInternes),
		}
		for _, q := range questions {
			row = append(row, sanitizeCSVCell(formatAnswerForCSV(r.Answers[q.ID])))
		}
		if err := w.Write(row); err != nil {
			return err
		}
	}

	w.Flush()
	return w.Error()
}
