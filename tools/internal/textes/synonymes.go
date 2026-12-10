package textes

import (
	"slices"
	"strings"
)

// Synonymes : groupes de formes équivalentes, en français et en anglais,
// normalisées par Fold. Une forme trouvée dans la requête (en mots entiers,
// pluriel en « s » toléré) est cherchée sous toutes les formes de son groupe,
// chacune comme expression exacte. Chaque forme doit figurer dans la section
// 3 « Termes et variantes » de _conventions/lexique.md (vérifié par les tests).
var Synonymes = [][]string{
	{"mot de passe", "password", "passphrase"},
	{"pare-feu", "firewall"},
	{"journalisation", "journaux", "logging"},
	{"chiffrement", "cryptage", "encryption"},
	{"dechiffrement", "decryption"},
	{"durcissement", "hardening"},
	{"authentification multifacteur", "authentification multi-facteur", "multi-factor authentication", "multifactor authentication", "mfa"},
	{"authentification", "authentication"},
	{"certificat", "certificate"},
	{"signature numerique", "signature electronique", "digital signature"},
	{"cle publique", "public key"},
	{"cle privee", "private key"},
	{"fonction de hachage", "hash function"},
	{"jeton d'acces", "access token"},
	{"vulnerabilite", "vulnerability"},
	{"gestion des correctifs", "patch management"},
	{"reponse aux incidents", "reponse a incident", "incident response"},
	{"zone demilitarisee", "dmz"},
	{"cloisonnement", "segmentation"},
	{"courriel", "messagerie electronique", "e-mail", "email"},
	{"deni de service", "denial of service"},
	{"hameconnage", "phishing"},
	{"rancongiciel", "ransomware"},
	{"logiciel malveillant", "maliciel", "malware"},
	{"renseignement en sources ouvertes", "osint"},
}

// normeMot ramène un mot au singulier selon la règle de singulier.
func normeMot(w string) string {
	rs := []rune(w)
	if n := len(rs); n >= 4 && rs[n-1] == 's' && rs[n-2] != 's' {
		return string(rs[:n-1])
	}
	return w
}

// formes associe chaque forme, découpée en mots au singulier, à son groupe.
type forme struct {
	mots   []string
	groupe int
}

var formes = func() []forme {
	var out []forme
	for g, grp := range Synonymes {
		for _, f := range grp {
			var ms []string
			for _, w := range strings.Fields(f) {
				ms = append(ms, normeMot(w))
			}
			out = append(out, forme{ms, g})
		}
	}
	// Les formes les plus longues d'abord : « authentification multifacteur »
	// avant « authentification ».
	slices.SortStableFunc(out, func(a, b forme) int { return len(b.mots) - len(a.mots) })
	return out
}()

// groupeDe renvoie le groupe de synonymes de la suite de mots ws (déjà
// normalisée) et le nombre de mots couverts à partir du début, ou -1.
func groupeDe(ws []string) (int, int) {
	for _, f := range formes {
		if len(f.mots) > len(ws) {
			continue
		}
		ok := true
		for i, m := range f.mots {
			if normeMot(ws[i]) != m {
				ok = false
				break
			}
		}
		if ok {
			return f.groupe, len(f.mots)
		}
	}
	return -1, 0
}

// PoidsSynonyme réduit le poids des occurrences d'une forme ajoutée par
// rapport à la forme écrite dans la requête : « mot de passe » fait remonter
// des RFC qui parlent de « password », sans passer devant les guides en
// français qui emploient le terme cherché.
const PoidsSynonyme = 0.5

// alternatives construit le terme d'un groupe : la forme écrite dans la
// requête (texte) en premier, puis les autres formes, chacune comme
// expression exacte.
func alternatives(texte string, g int) Terme {
	t := Terme{Texte: texte, Exact: true, Alternatives: []Terme{Exacte(texte)}}
	for _, f := range Synonymes[g] {
		if normeMot(f) != normeMot(texte) && f != texte && !(len(strings.Fields(f)) == len(strings.Fields(texte)) && memesMots(f, texte)) {
			t.Alternatives = append(t.Alternatives, Exacte(f))
		}
	}
	return t
}

// memesMots indique si a et b ont les mêmes mots au pluriel près.
func memesMots(a, b string) bool {
	wa, wb := strings.Fields(a), strings.Fields(b)
	for i := range wa {
		if normeMot(wa[i]) != normeMot(wb[i]) {
			return false
		}
	}
	return true
}

// poids compte les occurrences pondérées : la forme écrite compte 1, les
// formes ajoutées PoidsSynonyme.
func (t Terme) poids(s string) float64 {
	if len(t.Alternatives) == 0 {
		return float64(t.count(s))
	}
	n := float64(t.Alternatives[0].count(s))
	for _, a := range t.Alternatives[1:] {
		n += PoidsSynonyme * float64(a.count(s))
	}
	return n
}

// avecSynonymes remplace dans ts les formes de la table (une expression exacte
// entière, ou une suite de mots seuls consécutifs) par leur groupe, et renvoie
// les ajouts sous la forme « mot de passe → password, passphrase ».
func avecSynonymes(ts []Terme) ([]Terme, []string) {
	var out []Terme
	var notes []string
	ajout := func(texte string, g int) {
		t := alternatives(texte, g)
		out = append(out, t)
		var autres []string
		for _, a := range t.Alternatives[1:] {
			autres = append(autres, a.Texte)
		}
		notes = append(notes, texte+" → "+strings.Join(autres, ", "))
	}
	for i := 0; i < len(ts); {
		t := ts[i]
		if t.Exact {
			ws := strings.Fields(t.Texte)
			if g, n := groupeDe(ws); g >= 0 && n == len(ws) {
				ajout(t.Texte, g)
			} else {
				out = append(out, t)
			}
			i++
			continue
		}
		// Suite de mots seuls à partir de i.
		var ws []string
		for j := i; j < len(ts) && !ts[j].Exact; j++ {
			ws = append(ws, ts[j].Texte)
		}
		if g, n := groupeDe(ws); g >= 0 {
			ajout(strings.Join(ws[:n], " "), g)
			i += n
			continue
		}
		out = append(out, t)
		i++
	}
	return out, notes
}
