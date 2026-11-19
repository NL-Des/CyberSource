package rfc

import (
	"regexp"
	"strings"
)

// Retire indique l'emplacement d'une donnée personnelle supprimée.
const Retire = "[données personnelles retirées]"

var (
	emailRe = regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9-]+(?:\.[A-Za-z0-9-]+)*\.[A-Za-z]{2,}`)
	// Nom d'une personne devant son adresse : « Paul C. Bryan <x@y> »,
	// « Michael B. Jones, x@y ». Deux à quatre mots qui commencent par une
	// majuscule, initiales comprises.
	namedEmailRe = regexp.MustCompile(`(?:[A-Z][A-Za-z'’.-]*\s+){1,3}[A-Z][A-Za-z'’-]+\s*(?:<\s*|,\s+|\(\s*)` + emailRe.String() + `\s*[>)]?`)
	// Champ d'un modèle d'enregistrement qui nomme une personne :
	// « Author: Phil Hunt », « Contact: Michael B. Jones ».
	fieldNameRe = regexp.MustCompile(`\b(Author|Contact|Editor)(\s*:\s*)([A-Z][a-z]+(?: [A-Z]\.)* [A-Z][a-z'’-]+)\b`)
	// Attribution dans le texte : « written by Simon Josefsson ».
	writtenByRe = regexp.MustCompile(`\b(written by|courtesy of|contributed by)\s+[A-Z][a-z'’]+(?: [A-Z]\.)*(?: [A-Z][a-z'’]+){1,2}`)
	// Ligne « @author Nom » d'un commentaire de code.
	authorTagRe = regexp.MustCompile(`@author\s+.*$`)
)

// Domaines qui ne désignent pas une personne : exemples réservés (RFC 2606,
// RFC 6761), domaines fictifs usuels des exemples, identifiants de
// protocole (algorithmes SSH « nom@openssh.com »).
var neutralDomains = []string{
	"example", "test", "invalid", "localhost", "lit",
	"foo", "bar", "baz", "xyz", "foo-u", "host", "domain", "generic", "guess", "nil",
	"openssh", "libssh", "jensen", "work", "home",
}

// Parties locales ou domaines d'adresses de rôle (registres, listes).
var roleRe = regexp.MustCompile(`(?i)(^|[.-])(iana|ietf|iab|irtf|rfc-editor|list|lists|wg|registrar|specs|syslog|imap|sasl|ssh|hostmaster|postmaster|webmaster|abuse|namedroppers|action)([.-]|@|$)`)

// personalEmail indique si l'adresse désigne probablement une personne.
func personalEmail(addr string) bool {
	at := strings.LastIndex(addr, "@")
	if at < 0 {
		return false
	}
	local, domain := strings.ToLower(addr[:at]), strings.ToLower(addr[at+1:])
	if strings.Contains(domain, "example") {
		return false
	}
	for _, label := range strings.Split(domain, ".") {
		for _, n := range neutralDomains {
			if label == n {
				return false
			}
		}
	}
	if strings.HasSuffix(domain, "ietf.org") || strings.HasSuffix(domain, "iana.org") ||
		strings.HasSuffix(domain, "iab.org") || strings.HasSuffix(domain, "irtf.org") ||
		strings.HasSuffix(domain, "rfc-editor.org") || strings.HasPrefix(domain, "lists.") {
		return false
	}
	return !roleRe.MatchString(local + "@")
}

// scrubPersonal retire du Markdown les adresses électroniques personnelles,
// avec le nom qui les précède, et les mentions « @author » du code.
func scrubPersonal(md string) string {
	lines := strings.Split(md, "\n")
	for i, l := range lines {
		if strings.Contains(l, "@") {
			l = authorTagRe.ReplaceAllString(l, "@author "+Retire)
			l = namedEmailRe.ReplaceAllStringFunc(l, func(m string) string {
				if personalEmail(emailRe.FindString(m)) {
					return Retire
				}
				return m
			})
			l = emailRe.ReplaceAllStringFunc(l, func(m string) string {
				if personalEmail(m) {
					return Retire
				}
				return m
			})
		}
		l = writtenByRe.ReplaceAllString(l, "$1 "+Retire)
		l = fieldNameRe.ReplaceAllStringFunc(l, func(m string) string {
			sub := fieldNameRe.FindStringSubmatch(m)
			for _, w := range strings.Fields(sub[3]) {
				if notNames[w] {
					return m
				}
			}
			return sub[1] + sub[2] + Retire
		})
		lines[i] = l
	}
	return strings.Join(lines, "\n")
}

// Mots qui ne sont pas des noms de personne (« Message Author »…).
var notNames = map[string]bool{
	"Message": true, "Author": true, "Working": true, "Group": true, "Area": true,
	"Internet": true, "Engineering": true, "Steering": true, "Security": true, "Change": true,
}

// Liste d'auteurs en tête d'une référence sans titre entre guillemets :
// « Schneier, B., », « Meyer, S. and Matyas, S.M., »,
// « S. P. Miller, B. C. Neuman, and J. H. Saltzer, ».
var (
	// Particules d'un nom de famille : « B. de Weger », « van der Berg, J. ».
	refParticle  = `(?:(?:de|van|von|der|den|du|le|la|di|da|del) )*`
	refAuthor    = `(?:` + refParticle + `[A-Z][\w'’-]+(?: [A-Z][\w'’-]+)*, (?:[A-Z]\.)(?:[ -]?[A-Z]\.)*|(?:[A-Z]\.[ -]?)+ ?` + refParticle + `[A-Z][\w'’-]+)(?:, Ed\.)?`
	refAuthors   = refAuthor + `(?:(?:,? and |, )` + refAuthor + `)*(?:,? et al\.)?`
	refAuthorsRe = regexp.MustCompile(`^` + refAuthors + `(?:, |\.? |: )`)
	// Auteurs d'un document suivant dans la même référence (série BCP ou
	// STD : « …, March 2021. Sheffer, Y., …, and T. Fossati, "Title" »).
	innerAuthorsRe = regexp.MustCompile(`([.>]) ` + refAuthors + `, "`)
)
