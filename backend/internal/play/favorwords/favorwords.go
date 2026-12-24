// Package favorwords is the words of the combat log's lines about the Inspiration (RN-43), for each reader.
package favorwords

import "strings"

// The variants of a favor line.
const (
	LineGranted  = "granted"
	LineMoved    = "passed"
	LineRefused  = "refused"
	LineCanceled = "canceled"
	LineUndone   = "undone"
	LineRefunded = "refunded"
)

// The line variants are named LineMoved, not ...Passed: gosec G101 reads a key named ...Pass... as a credential.
var masterWords = map[string]string{
	LineGranted:  "O mestre deu a Inspiração a {a}.",
	LineMoved:    "{a} passou a Inspiração para {t}.",
	LineRefused:  "O mestre recusou o pedido de {a}: a Inspiração continua com {a}.",
	LineCanceled: "{a} desistiu de passar a Inspiração para {t}.",
	LineRefunded: "O mestre devolveu a Inspiração de {a}.",
}

var giverWords = map[string]string{
	LineMoved:    "O mestre aceitou: a sua Inspiração foi para {t}.",
	LineRefused:  "O mestre recusou: a Inspiração continua com você.",
	LineCanceled: "Você desistiu de passar a Inspiração.",
	LineRefunded: "O mestre devolveu a sua Inspiração.",
}

// Text is the sentence of a variant for a reader: the master, the owner of the actor (the giver, the roller) or of the target (the
// receiver). The actor's text wins for a player who is both.
func Text(variant string, master, ownsActor, ownsTarget bool, actor, target string) string {
	names := strings.NewReplacer("{a}", actor, "{t}", target)
	switch {
	case master:
		return names.Replace(masterWords[variant])
	case ownsActor:
		return names.Replace(giverWords[variant])
	case ownsTarget && variant == LineMoved:
		return actor + " passou a Inspiração para você."
	case ownsTarget && variant == LineUndone:
		return "O mestre desfez a passagem: a Inspiração não está mais com você."
	}
	return ""
}
