package rfc

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"cybersource/tools/internal/lint"
	"cybersource/tools/internal/textes"
)

// Les fixtures de testdata/ sont des extraits réels des RFC 9325 (format
// v3, non paginé), 5280 (format v2, paginé) et 1035 (ancien format, sans
// indentation), avec un extrait de rfc-index.txt.

var now = time.Date(2026, 11, 19, 12, 0, 0, 0, lint.Paris)

func convertFixture(t *testing.T, n int, entrees map[int]bool) string {
	t.Helper()
	src, err := os.ReadFile(filepath.Join("testdata", "rfc"+strconv.Itoa(n)+".txt"))
	if err != nil {
		t.Fatal(err)
	}
	idx, err := os.ReadFile(filepath.Join("testdata", IndexFile))
	if err != nil {
		t.Fatal(err)
	}
	meta := ParseIndex(string(idx))[n]
	return Convert(string(src), ConvertOptions{Meta: meta, ConvertiLe: "2026-11-19", Entrees: entrees}).Markdown
}

// headings renvoie les titres hors blocs de code.
func headings(md string) []string {
	var out []string
	code := false
	for _, l := range strings.Split(md, "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), "```") {
			code = !code
			continue
		}
		if !code && strings.HasPrefix(l, "#") {
			out = append(out, l)
		}
	}
	return out
}

func contains(t *testing.T, md string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(md, w) {
			t.Errorf("absent : %q", w)
		}
	}
}

func absent(t *testing.T, md string, nots ...string) {
	t.Helper()
	for _, w := range nots {
		if strings.Contains(md, w) {
			t.Errorf("présent à tort : %q", w)
		}
	}
}

func TestConvert9325(t *testing.T) {
	md := convertFixture(t, 9325, map[int]bool{2119: true})

	contains(t, md,
		"---\nentree: 10-referentiels/rfc-9325.md\ntexte_source: https://www.rfc-editor.org/rfc/rfc9325.txt\n"+
			"version_document: \"BCP 195 (2022-11), RFC 9325\"\nmet_a_jour: [RFC 5288, RFC 6066]\nremplace: [RFC 7525]\nconverti_le: 2026-11-19\n---\n## Abstract\n",
		// Listes et paragraphe de continuation.
		"- Implementations MUST NOT negotiate SSL version 2.\n\n  Rationale: Today, SSLv2 is considered insecure [RFC6176].",
		// Recollage sans espace après « / » et « - » en fin de ligne.
		"versions of SSL/TLS and to start", "lacks a per-record Initialization",
		// Citation v3.
		"> If the server understood the ClientHello extension but does not recognize the server name, the server SHOULD take one of two actions:",
		// Listes imbriquées.
		"- High-level differences:\n\n  - Described the expectations",
		// Références, avec lien vers l'entrée de la base.
		"- [RFC2119] \"Key words for use in RFCs to Indicate Requirement Levels\", BCP 14, RFC 2119, DOI 10.17487/RFC2119, March 1997, <https://www.rfc-editor.org/info/rfc2119>. Entrée de la base : [RFC 2119](../10-referentiels/rfc-2119.md).",
		// Annexe.
		"## "+TitreAnnexe+"\n\n### §3.1.1 SSL/TLS Protocol Versions\n\n- **E1** · MUST NOT · §3.1.1 — Implementations MUST NOT negotiate SSL version 2.\n",
		"· SHOULD, MUST · §3.1.1 — Implementations SHOULD support TLS 1.3 [RFC8446] and, if implemented, MUST prefer to negotiate TLS 1.3 over earlier versions of TLS.",
	)
	absent(t, md, "Status of This Memo", "Copyright Notice", "Table of Contents", "Authors' Addresses",
		"yaronf.ietf@gmail.com", "ISSN: 2070-1721", "\uFEFF",
		"[RFC3766] Orman, H. and P. Hoffman, \"Determining Strengths For Public Keys Used For Exchanging Symmetric Keys\", BCP 86, RFC 3766, DOI 10.17487/RFC3766, April 2004, <https://www.rfc-editor.org/info/rfc3766>. Entrée")

	want := []string{
		"## Abstract", "## 1. Introduction", "## 2. Terminology", "## 3. General Recommendations",
		"### 3.1. Protocol Versions", "#### 3.1.1. SSL/TLS Protocol Versions", "#### 3.1.2. DTLS Protocol Versions",
		"#### 3.1.3. Fallback to Lower Versions", "### 3.7. Server Name Indication (SNI)", "## 8. References",
		"### 8.1. Normative References", "## Appendix A. Differences from RFC 7525",
		"## " + TitreAnnexe,
	}
	got := headings(md)
	var body []string
	for _, h := range got {
		if !strings.HasPrefix(h, "### §") {
			body = append(body, h)
		}
	}
	if strings.Join(body, "\n") != strings.Join(want, "\n") {
		t.Errorf("titres :\n%s\nattendu :\n%s", strings.Join(body, "\n"), strings.Join(want, "\n"))
	}

	// Annexe : identifiants séquentiels, ni MAY seul, ni phrase type de la
	// section Terminology, ni citation entre guillemets, ni « MUST-level ».
	annexe := md[strings.Index(md, "## "+TitreAnnexe):]
	ids := regexp.MustCompile(`\*\*E(\d+)\*\*`).FindAllStringSubmatch(annexe, -1)
	if len(ids) == 0 {
		t.Fatal("annexe vide")
	}
	for i, m := range ids {
		if m[1] != strconv.Itoa(i+1) {
			t.Fatalf("identifiant %d = E%s, attendu E%d", i, m[1], i+1)
		}
	}
	absent(t, annexe, "interpreted as described", "Added TLS 1.3 at a", "MUST-level", "If the server understood")
	for _, l := range strings.Split(annexe, "\n") {
		if strings.HasPrefix(l, "- **E") && !keywordRe.MatchString(strings.SplitN(l, " — ", 2)[1]) {
			t.Errorf("exigence sans mot-clé retenu : %s", l)
		}
	}

	// Le texte se lit avec le package textes, et §3.1.1 est trouvé sans ambiguïté.
	tx, err := textes.Parse("_textes/rfc-9325.md", md)
	if err != nil {
		t.Fatal(err)
	}
	if tx.TexteSource == "" || len(tx.Sections) != len(got) {
		t.Errorf("textes.Parse : source %q, %d sections, attendu %d", tx.TexteSource, len(tx.Sections), len(got))
	}
	if s, _, err := tx.Section("3.1.1"); err != nil || s.Titre != "3.1.1. SSL/TLS Protocol Versions" {
		t.Errorf("Section(3.1.1) = %q, %v", s.Titre, err)
	}
}

func TestConvert5280(t *testing.T) {
	md := convertFixture(t, 5280, nil)
	contains(t, md,
		"version_document: \"Proposed Standard (2008-05), RFC 5280\"",
		// Paragraphe recollé à travers un saut de page.
		"certificate-using client, certificates can be distributed via untrusted communications and server systems",
		// ASN.1 coupé par un saut de page : un seul bloc, texte exact.
		"```\nCertificate  ::=  SEQUENCE  {\n     tbsCertificate       TBSCertificate,",
		"     issuerUniqueID  [1]  IMPLICIT UniqueIdentifier OPTIONAL,\n                          -- If present, version MUST be v2 or v3\n     subjectUniqueID [2]  IMPLICIT UniqueIdentifier OPTIONAL,",
		// Définition à indentation suspendue.
		"- **end entity:** user of PKI certificates and/or end user system that is the subject of a certificate;",
		"##### 4.2.1.3. Key Usage",
		"- [RFC2119] \"Key words for use in RFCs to Indicate Requirement Levels\", BCP 14, RFC 2119, March 1997.",
		"### §4.1.1.2 signatureAlgorithm",
	)
	absent(t, md, "[Page", "RFC 5280            PKIX", "Cooper, et al.", "Full Copyright Statement",
		"Intellectual Property", "Authors' Addresses", "Status of This Memo")
	annexe := md[strings.Index(md, "## "+TitreAnnexe):]
	absent(t, annexe, "If present, version MUST be")
	if n := strings.Count(md, "```"); n%2 != 0 {
		t.Errorf("%d délimiteurs de code : bloc non fermé", n)
	}
}

func TestConvert1035(t *testing.T) {
	md := convertFixture(t, 1035, nil)
	contains(t, md,
		"version_document: \"STD 13 (1987-11), RFC 1035\"\nremplace: [RFC 882, RFC 883, RFC 973]\nconverti_le: 2026-11-19\n---\n## 1. STATUS OF THIS MEMO\n",
		"### 2.2. Common configurations", "#### 3.2.2. TYPE values", "## 9. REFERENCES and BIBLIOGRAPHY",
		"obtains a new copy of updated zones from master files stored locally",
		"```\n             Local Host                        |  Foreign\n",
		"|  User   |-------------->|          |---------|->|Foreign |",
		"- **A** 1 a host address",
		"- **CS** 2 the CSNET class (Obsolete - used only for examples in some obsolete RFCs)",
	)
	absent(t, md, "[Page", "Mockapetris", "Table of Contents", "Network Working Group", TitreAnnexe)
	if h := headings(md); len(h) != 9 {
		t.Errorf("%d titres, attendu 9 : %q", len(h), h)
	}
}

func TestTable(t *testing.T) {
	g := group{lines: strings.Split(`    +=========+==========+
    | Suite   | Ref      |
    +=========+==========+
    | TLS_A   | [RFC1]   |
    +---------+----------+
    | TLS_B   | [RFC2]   |
    | (long)  | [RFC3]   |
    +---------+----------+`, "\n")}
	got, ok := table(g)
	want := "| Suite | Ref |\n| --- | --- |\n| TLS_A | [RFC1] |\n| TLS_B (long) | [RFC2] [RFC3] |"
	if !ok || strings.Join(got, "\n") != want {
		t.Errorf("table = %v\n%s", ok, strings.Join(got, "\n"))
	}
	box := group{lines: []string{"    +--------+", "    | Header |", "    +--------+"}}
	if _, ok := table(box); ok {
		t.Error("schéma en boîtes pris pour un tableau")
	}
	if !strongCode(box, 3) {
		t.Error("schéma en boîtes non reconnu comme code")
	}
}

func TestSentencesKeywords(t *testing.T) {
	s := sentences(`Clients MUST check (e.g., the name) as in Section 3.1. Servers SHOULD NOT reuse keys. See [RFC1] for "MUST".`)
	if len(s) != 3 || s[0] != "Clients MUST check (e.g., the name) as in Section 3.1." {
		t.Errorf("phrases = %q", s)
	}
	tests := map[string]string{
		"Clients MUST NOT and SHOULD use X; servers MUST too.": "MUST NOT,SHOULD,MUST",
		"Implementations MAY do this; it is OPTIONAL.":         "",
		`The status changed from "SHOULD NOT" to "MUST NOT".`:  "",
		"MUST-level requirement for ALPN.":                     "",
		"It is NOT RECOMMENDED to do so, it is RECOMMENDED.":   "NOT RECOMMENDED,RECOMMENDED",
		"the client must not do this.":                         "",
	}
	for in, want := range tests {
		if got := strings.Join(keywords(in), ","); got != want {
			t.Errorf("keywords(%q) = %q, attendu %q", in, got, want)
		}
	}
}

func TestMetaFromHeader(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("testdata", "rfc9325.txt"))
	if err != nil {
		t.Fatal(err)
	}
	m := metaFromHeader(9325, strings.TrimPrefix(string(src), "\uFEFF"))
	if got := m.VersionDocument(); got != "BCP 195 (2022-11), RFC 9325" {
		t.Errorf("VersionDocument = %q", got)
	}
}

// repoTest crée un dépôt minimal avec des entrées RFC.
func repoTest(t *testing.T, nums ...string) string {
	t.Helper()
	root := t.TempDir()
	must := func(err error) {
		if err != nil {
			t.Fatal(err)
		}
	}
	must(os.WriteFile(filepath.Join(root, "architecture.md"), []byte("# Architecture\n"), 0o644))
	must(os.MkdirAll(filepath.Join(root, EntriesDir), 0o755))
	must(os.MkdirAll(filepath.Join(root, textes.Dir), 0o755))
	for _, n := range nums {
		entry := "---\ntitre: \"RFC " + n + "\"\ntype: referentiel\norganisme: IETF\nlien: https://www.rfc-editor.org/rfc/rfc" + n +
			"\ndomaines: [crypto]\nlangue: en\nsource: officielle\nverifie_le: 2026-11-19\n---\nCorps.\n"
		must(os.WriteFile(filepath.Join(root, EntriesDir, "rfc-"+n+".md"), []byte(entry), 0o644))
	}
	return root
}

func TestRun(t *testing.T) {
	root := repoTest(t, "9325", "7525")
	var log bytes.Buffer
	err := Run(root, Options{Source: "testdata", Now: now}, &log)
	if err == nil || !strings.Contains(log.String(), "rfc-7525 : refusée (Obsoleted by RFC9325)") {
		t.Fatalf("7525 obsolète non refusée : %v\n%s", err, log.String())
	}
	data, err := os.ReadFile(filepath.Join(root, textes.Dir, "rfc-9325.md"))
	if err != nil {
		t.Fatalf("rfc-9325.md non écrit : %v\n%s", err, log.String())
	}
	entries := map[string]bool{EntriesDir + "/rfc-9325.md": true}
	if issues := lint.CheckTexte(textes.Dir+"/rfc-9325.md", string(data), entries, now); len(issues) != 0 {
		t.Errorf("cyber lint : %v", issues)
	}

	// Texte existant : ignoré sans --force.
	if err := os.WriteFile(filepath.Join(root, textes.Dir, "rfc-9325.md"), []byte("ancien"), 0o644); err != nil {
		t.Fatal(err)
	}
	log.Reset()
	if err := Run(root, Options{Source: "testdata", Now: now, Numeros: []int{9325}}, &log); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(root, textes.Dir, "rfc-9325.md")); string(b) != "ancien" {
		t.Error("texte existant écrasé sans --force")
	}

	// --force : reconversion, et RFC obsolète acceptée.
	src := t.TempDir()
	for _, f := range []string{"rfc9325.txt", IndexFile} {
		b, err := os.ReadFile(filepath.Join("testdata", f))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(src, f), b, 0o644); err != nil {
			t.Fatal(err)
		}
		if f == "rfc9325.txt" {
			os.WriteFile(filepath.Join(src, "rfc7525.txt"), b, 0o644)
		}
	}
	log.Reset()
	if err := Run(root, Options{Source: src, Now: now, Force: true}, &log); err != nil {
		t.Fatalf("--force : %v\n%s", err, log.String())
	}
	for _, n := range []string{"9325", "7525"} {
		b, _ := os.ReadFile(filepath.Join(root, textes.Dir, "rfc-"+n+".md"))
		if !strings.HasPrefix(string(b), "---\nentree: 10-referentiels/rfc-"+n+".md\n") {
			t.Errorf("rfc-%s.md non reconverti avec --force", n)
		}
	}

	// RFC sans entrée : refusée hors --sortie, acceptée avec --sortie.
	log.Reset()
	if err := Run(root, Options{Source: "testdata", Now: now, Numeros: []int{1035}}, &log); err == nil {
		t.Error("RFC sans entrée convertie dans _textes/")
	}
	out := t.TempDir()
	if err := Run(root, Options{Source: "testdata", Now: now, Numeros: []int{1035}, Sortie: out}, &log); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(out, "rfc-1035.md")); err != nil {
		t.Error("--sortie : rfc-1035.md non écrit")
	}
}

func TestRefsTitre(t *testing.T) {
	cases := map[string]bool{
		"References":                                    true,
		"Normative References":                          true,
		"Informative References":                        true,
		"Informational References":                      true,
		"REFERENCES and BIBLIOGRAPHY":                   true,
		"Normative References for GSS-API Implementors": true,
		"Normative Reference":                           true,
		"Reference Architecture":                        false,
		"Reference Model":                               false,
		"Key Server Preferences":                        false,
		"Symmetric Algorithm Preferences":               false,
		"URI References":                                false,
		"Transform References":                          false,
		"CRL References":                                false,
		"Cross-References":                              false,
		"External References":                           false,
	}
	for name, want := range cases {
		if got := refsTitleRe.MatchString(name); got != want {
			t.Errorf("%q : section de références = %v, attendu %v", name, got, want)
		}
	}
}

func TestContinuesSautDePage(t *testing.T) {
	cases := []struct {
		l1, l2 string
		want   bool
	}{
		// Paragraphe coupé par le saut de page.
		{"   the server MUST return a response with", "   status code 415.", true},
		// Puce sans point final, suivie d'un nouveau paragraphe moins indenté.
		{"   o  the corresponding private key is known to have been compromised", "   Because client requests in ACME carry JWS objects", false},
		// Suite du texte d'une puce, à la colonne du texte.
		{"   o  \"alg\" is \"ES256\" but \"jwk\" does not contain a valid P-256 public", "      key", true},
		// Fin d'un exemple JSON en bas de page, puis un paragraphe.
		{"   }", "   If such a CA requires that newAccount requests contain an", false},
		// Paragraphe en bas de page, puis une structure en haut de la suivante.
		{"   follows (see also Section 2):", "      enum {", false},
	}
	for _, c := range cases {
		if got := continues(c.l1, c.l2, 3); got != c.want {
			t.Errorf("continues(%q, %q) = %v, attendu %v", c.l1, c.l2, got, c.want)
		}
	}
}

func TestAbnfGroup(t *testing.T) {
	abnf := []string{
		"   date-fullyear   = 4DIGIT",
		"   date-mday       = 2DIGIT  ; 01-28, 01-29, 01-30, 01-31 based on",
		"                             ; month/year",
		"   partial-time    = time-hour \":\" time-minute \":\" time-second",
		"                     [time-secfrac]",
	}
	if !abnfGroup(abnf) {
		t.Error("règles ABNF au niveau du paragraphe non reconnues")
	}
	prose := []string{
		"   The test token shared secret uses the ASCII string value",
		"   \"12345678901234567890\".  With Time Step X = 30, and the Unix",
	}
	if abnfGroup(prose) {
		t.Error("paragraphe pris pour de l'ABNF")
	}
	prose2 := []string{
		"   X = 30 is the default time step, and implementations",
		"   SHOULD use it.",
	}
	if abnfGroup(prose2) {
		t.Error("paragraphe commençant par une affectation pris pour de l'ABNF")
	}
}

func TestTitreAvecEgalDansLaTOC(t *testing.T) {
	sommaire := toc{nums: map[string]bool{"A.1": true, "3.2.2": true, "5.4": true}}
	for _, l := range []string{
		"A.1.  p = 1 mod 4",
		"3.2.2.  Simple String Expansion: {var}",
		"5.4.  Example of HOTP Computation for Digit = 6",
	} {
		if _, ok := parseHeading(l, 3, sommaire, true); !ok {
			t.Errorf("%q : titre de la table des matières non reconnu", l)
		}
	}
	// Absent de la table des matières : une ligne d'ABNF n'est pas un titre.
	if _, ok := parseHeading("3.2.3 = foo", 3, sommaire, true); ok {
		t.Error("ligne avec « = » hors table des matières prise pour un titre")
	}
}

func TestTitresAnnexes(t *testing.T) {
	sommaire := toc{nums: map[string]bool{"Appendix A": true, "Appendix A.1": true, "Appendix A.1.1": true}}
	cases := []struct {
		l     string
		level int
		num   string
	}{
		{"Appendix A.  Example Messages", 2, "A"},
		{"Appendix A.1.  Addressing Examples", 3, "A.1"},
		{"Appendix A.1.1.  A Message from One Person to Another", 4, "A.1.1"},
		{"Appendix A.", 2, "A"},
	}
	for _, c := range cases {
		h, ok := parseHeading(c.l, 0, sommaire, true)
		if !ok || h.level != c.level || h.num != c.num {
			t.Errorf("%q : %+v %v, attendu niveau %d, numéro %s", c.l, h, ok, c.level, c.num)
		}
	}
	// Sans table des matières, « Appendix A » seul n'est pas un titre.
	if _, ok := parseHeading("Appendix A", 0, toc{}, true); ok {
		t.Error("« Appendix A » sans texte ni table des matières pris pour un titre")
	}
}

func TestAdressesRetirees(t *testing.T) {
	for _, n := range []string{"Authors' Addresses", "Author's Address", "AUTHORS' ADDRESSES", "Editor's Address", "Editors' Addresses"} {
		if !addressTitle(n) {
			t.Errorf("%q devrait être retiré", n)
		}
	}
	for _, n := range []string{"Contact", "Address Allocation", "IP Addresses"} {
		if addressTitle(n) {
			t.Errorf("%q ne devrait pas être retiré", n)
		}
	}
}

func TestDonneesPersonnelles(t *testing.T) {
	for _, n := range []string{"Acknowledgements", "Acknowledgments", "Acknowledgement", "Contributors", "Contributors and Acknowledgements", "Working Group", "IAB Members at the Time of Approval", "IAB Members at the time of this writing"} {
		if !personalTitle(n) {
			t.Errorf("%q devrait être retiré", n)
		}
	}
	for _, n := range []string{"Generating Acknowledgments", "Acknowledgment Frequency", "Author Domain", "Authorization"} {
		if personalTitle(n) {
			t.Errorf("%q ne devrait pas être retiré", n)
		}
	}
	cases := map[string]string{
		`Bradner, S., "Key words for use in RFCs", BCP 14, RFC 2119.`:          `"Key words for use in RFCs", BCP 14, RFC 2119.`,
		`P. Mockapetris, "Domain names", RFC 882.`:                             `"Domain names", RFC 882.`,
		`Sheffer, Y., Ed., Saint-Andre, P., and T. Fossati, "Recommendations"`: `"Recommendations"`,
		`IANA, "TLS Cipher Suites", <https://www.iana.org/>.`:                  `IANA, "TLS Cipher Suites", <https://www.iana.org/>.`,
		`National Institute of Standards and Technology, "FIPS 186-5".`:        `National Institute of Standards and Technology, "FIPS 186-5".`,
	}
	for in, want := range cases {
		if got := stripAuthors(in); got != want {
			t.Errorf("stripAuthors(%q) = %q, attendu %q", in, got, want)
		}
	}
}

func TestBaseIndent(t *testing.T) {
	para := "   Clients MUST NOT offer and servers MUST NOT select these cipher suites in connections."
	var table []string
	for i := 0; i < 40; i++ {
		table = append(table, "    TLS_DH_DSS_WITH_AES_128_CBC_SHA          Y      [RFC5246]")
	}
	lines := append([]string{para, para, para}, table...)
	if got := baseIndent(lines); got != 3 {
		t.Errorf("tableau majoritaire : base %d, attendu 3", got)
	}
	glossaire := []string{
		"   Domain name:  The text below defines the name of a node within the tree of names.",
		"      A domain name is the list of labels on the path from the node to the root of the tree.",
		"      A domain name is the list of labels on the path from the node to the root of the tree.",
		"      A domain name is the list of labels on the path from the node to the root of the tree.",
		"   Label:  An ordered list of zero or more octets that makes up a portion of a domain name.",
	}
	if got := baseIndent(glossaire); got != 3 {
		t.Errorf("glossaire : base %d, attendu 3", got)
	}
	pied := "Sheffer, et al.  Best Current Practice and other words here      [Page 5]"
	if got := baseIndent([]string{pied, pied, pied, pied, para}); got != 3 {
		t.Errorf("pieds de page comptés : base %d, attendu 3", got)
	}
}

func TestStructTLS(t *testing.T) {
	g := group{lines: []string{
		"      struct {",
		"          ProtocolVersion legacy_version = 0x0303;    /* TLS v1.2 */",
		"          Random random;",
		"          opaque legacy_session_id<0..32>;",
		"          CipherSuite cipher_suites<2..2^16-2>;",
		"          opaque legacy_compression_methods<1..2^8-1>;",
		"          Extension extensions<7..2^16-1>;",
		"      } ClientHello;",
	}}
	if !strongCode(g, 3) {
		t.Error("structure du langage de présentation TLS non reconnue comme du code")
	}
}

func TestBraceGroup(t *testing.T) {
	code := []string{
		"   func certMatches(connection, host) {",
		"     // Assume a handy function to return if the server",
		"     // certificate presented in \"connection\" is valid for \"host\".",
		"   }",
	}
	if !braceGroup(code) {
		t.Error("pseudo-code au niveau du paragraphe non reconnu")
	}
	prose := []string{
		"   The set {a, b} is described below, and the members of",
		"   the set are ordered.",
	}
	if braceGroup(prose) {
		t.Error("paragraphe avec accolades pris pour du code")
	}
	if !continues("   func certMatches(connection, host) {", "     // Assume a handy function", 3) {
		t.Error("bloc ouvert en bas de page non poursuivi")
	}
}

func TestCLikeGroup(t *testing.T) {
	if !cLikeGroup([]string{"   import javax.crypto.Mac;", "   import javax.crypto.spec.SecretKeySpec;"}) {
		t.Error("imports Java non reconnus")
	}
	if !cLikeGroup([]string{"   /**", "    * This class contains static methods", "    */"}) {
		t.Error("commentaire Javadoc non reconnu")
	}
	if cLikeGroup([]string{"   *  the first item of the list;", "      and its continuation;"}) {
		t.Error("liste à puces prise pour du code")
	}
	if cLikeGroup([]string{"   The server MUST do this; the client", "   SHOULD do that, and the result is", "   then sent."}) {
		t.Error("paragraphe pris pour du code")
	}
}

func TestDeclarationTLS(t *testing.T) {
	for _, l := range []string{"      enum { red(3), blue(5), white(7) } Color;", "      struct {} Empty;"} {
		if !strongCode(group{lines: []string{l}}, 3) {
			t.Errorf("%q : déclaration non reconnue comme du code", l)
		}
	}
	if strongCode(group{lines: []string{"   The set {a, b} is used by the client;"}}, 3) {
		t.Error("phrase au niveau du paragraphe prise pour du code")
	}
}

func TestScrubPersonal(t *testing.T) {
	cases := map[string]string{
		"Author: Paul C. Bryan <pbryan@anode.ca>":                                  "Author: " + Retire,
		"- Author: Michael B. Jones, mbj@microsoft.com":                            "- Author: " + Retire,
		"PA-ALT-PRINC 24 (crawdad@fnal.gov) PA-SAM":                                "PA-ALT-PRINC 24 (" + Retire + ") PA-SAM",
		"* @author Loren Hart":                                                     "* @author " + Retire,
		`"emails": [{"value": "bjensen@example.com"}]`:                             `"emails": [{"value": "bjensen@example.com"}]`,
		"curve25519-sha256@libssh.org":                                             "curve25519-sha256@libssh.org",
		"The working group can be contacted via the mailing list: syslog@ietf.org": "The working group can be contacted via the mailing list: syslog@ietf.org",
	}
	for in, want := range cases {
		if got := scrubPersonal(in); got != want {
			t.Errorf("scrubPersonal(%q) = %q, attendu %q", in, got, want)
		}
	}
}

func TestAnnexeTableauEtNew(t *testing.T) {
	c := &converter{sec: heading{level: 3, num: "2.1", name: "Encryption"}}
	tab := []string{"| Name | Status |", "| --- | --- |", "| ENCR_AES_CBC | MUST |", "| ENCR_DES | MUST NOT |"}
	c.tableau(tab, tableKeywords)
	c.prose("OLD:")
	c.quoted("> Clients SHOULD use TLS 1.1.")
	c.prose("NEW:")
	c.quoted("> Clients MUST use TLS 1.2.")
	md, n := exigences(c.units)
	if n != 2 {
		t.Fatalf("%d exigences, attendu 2 :\n%s", n, md)
	}
	for _, want := range []string{
		"- **E1** · MUST, MUST NOT · §2.1 — Tableau :",
		"  | ENCR_DES | MUST NOT |",
		"- **E2** · MUST · §2.1 — Clients MUST use TLS 1.2.",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("absent : %q\n%s", want, md)
		}
	}
	if strings.Contains(md, "TLS 1.1") {
		t.Error("texte OLD repris dans l'annexe")
	}
	if codeTableKeywords([]string{"; registry [9].  SMTP servers SHOULD NOT", "foo = bar ; MUST be zero"}) {
		t.Error("commentaire ABNF pris pour un tableau")
	}
	if !codeTableKeywords([]string{"| ENCR_AES_CBC           | MUST     | No    | (*)     |"}) {
		t.Error("tableau encadré non reconnu")
	}
	if !codeTableKeywords([]string{"3des-cbc         REQUIRED          three-key 3DES in CBC mode"}) {
		t.Error("tableau aligné non reconnu")
	}
}

func TestScrubPersonalExemples(t *testing.T) {
	cases := map[string]string{
		"Report-ID: <735ff.e317+bf22029@mailexample.net>": "Report-ID: <735ff.e317+bf22029@mailexample.net>",
		"the mailbox HOSTMASTER@SRI-NIC.ARPA is mapped":   "the mailbox HOSTMASTER@SRI-NIC.ARPA is mapped",
		"mail for Mockapetris@ISI.EDU, it would":          "mail for " + Retire + ", it would",
	}
	for in, want := range cases {
		if got := scrubPersonal(in); got != want {
			t.Errorf("scrubPersonal(%q) = %q, attendu %q", in, got, want)
		}
	}
}

func TestNomsSansAdresse(t *testing.T) {
	cases := map[string]string{
		"Author: Phil Hunt":         "Author: " + Retire,
		"Author: Message Author":    "Author: Message Author",
		"Contact: Michael B. Jones": "Contact: " + Retire,
		"Change controller: IETF":   "Change controller: IETF",
		"Author of this document":   "Author of this document",
	}
	for in, want := range cases {
		if got := scrubPersonal(in); got != want {
			t.Errorf("scrubPersonal(%q) = %q, attendu %q", in, got, want)
		}
	}
	refs := map[string]string{
		"Schneier, B., Applied Cryptography, Section 8.6, John Wiley & Sons, 1994.":                     "Applied Cryptography, Section 8.6, John Wiley & Sons, 1994.",
		"Meyer, S. and Matyas, S.M., Cryptography, New York Wiley, 1982.":                               "Cryptography, New York Wiley, 1982.",
		"S. P. Miller, B. C. Neuman, J. I. Schiller, and J. H. Saltzer, Section E.2.1: Kerberos, 1987.": "Section E.2.1: Kerberos, 1987.",
		"J. Pato, Using Pre-Authentication, OSF DCE RFC 26, 1992.":                                      "Using Pre-Authentication, OSF DCE RFC 26, 1992.",
		"CCITT. Recommendation X.208: Specification of ASN.1, 1988.":                                    "CCITT. Recommendation X.208: Specification of ASN.1, 1988.",
		"ITU-T Recommendation X.680 (2002) | ISO/IEC 8824-1:2002, Information technology.":              "ITU-T Recommendation X.680 (2002) | ISO/IEC 8824-1:2002, Information technology.",
	}
	for in, want := range refs {
		if got := stripAuthors(in); got != want {
			t.Errorf("stripAuthors(%q) = %q, attendu %q", in, got, want)
		}
	}
}

func TestReferencesAcademiques(t *testing.T) {
	refs := map[string]string{
		"H. Dobbertin. Cryptanalysis of MD4. In Proceedings, 1996.":       "Cryptanalysis of MD4. In Proceedings, 1996.",
		"Nguyen, P.Q.: Full key-recovery attacks on HMAC/NMAC-MD4. 2007.": "Full key-recovery attacks on HMAC/NMAC-MD4. 2007.",
		"X. Wang and H. Yu. How to Break MD5. LNCS 3494.":                 "How to Break MD5. LNCS 3494.",
		"Y.L. Yin. Forgery and partial key-recovery attacks.":             "Forgery and partial key-recovery attacks.",
	}
	for in, want := range refs {
		if got := stripAuthors(in); got != want {
			t.Errorf("stripAuthors(%q) = %q, attendu %q", in, got, want)
		}
	}
	if got := scrubPersonal("sections that were written by Simon Josefsson (\"the author\")"); got != "sections that were written by "+Retire+" (\"the author\")" {
		t.Errorf("attribution non retirée : %q", got)
	}
}

func TestBaseIndentGlossaire4949(t *testing.T) {
	// Plus de lignes de définition (6) que de prose (3) : l'Abstract donne
	// la base.
	para := "   This Glossary provides definitions, abbreviations, and explanations of terminology."
	def := "      (I) A cryptographic key that is used in an asymmetric cryptographic algorithm here."
	lines := []string{"Abstract", "", para, "", "1.  Introduction", "", para}
	for i := 0; i < 30; i++ {
		lines = append(lines, "", "   $ term", def, def)
	}
	if got := baseIndent(lines); got != 3 {
		t.Errorf("glossaire 4949 : base %d, attendu 3", got)
	}
}

func TestGlossaire(t *testing.T) {
	src := strings.Join([]string{
		"   $ asymmetric key",
		"      (I) A cryptographic key that is used in an asymmetric",
		"      cryptographic algorithm. (See: public key.)",
		"",
		"      Tutorial: Asymmetric algorithms have key management advantages.",
		"",
		"   $ accounting See: COMSEC accounting.",
		"",
		"   $ Diffie-Hellman",
		"   $ Diffie-Hellman-Merkle",
		"      (N) A key-agreement algorithm published in 1976.",
		"",
		"   $ access",
		"      1. (I) The ability and means to communicate with a system.",
		"",
		"      2. (O) /formal model/ \"A specific type of interaction between a",
		"      subject and an object.\" [NCS04]",
		"",
		"   $ Attacker:  An entity that works against one or more privacy",
		"      protection goals.",
		"",
		"   $ openssl genrsa -out rsa.private 1024",
		"",
		"   This results in the file rsa.private.",
	}, "\n")
	c := &converter{sec: heading{level: 2, num: "4", name: "Definitions"}}
	got := strings.Join(c.blocks(groups(strings.Split(src, "\n")), 3), "\n")
	for _, want := range []string{
		"### asymmetric key\n\n(I) A cryptographic key that is used in an asymmetric cryptographic algorithm. (See: public key.)\n\nTutorial: Asymmetric",
		"### accounting\n\nSee: COMSEC accounting.",
		"### Diffie-Hellman / Diffie-Hellman-Merkle\n\n(N) A key-agreement",
		"2. (O) /formal model/ \"A specific type of interaction between a subject and an object.\" [NCS04]",
		"### Attacker\n\nAn entity that works against one or more privacy protection goals.",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("glossaire : %q absent de\n%s", want, got)
		}
	}
	// Une invite shell n'est pas un terme.
	if strings.Contains(got, "### openssl") {
		t.Errorf("invite shell prise pour un terme :\n%s", got)
	}
	if c.subs != 5 {
		t.Errorf("%d titres de glossaire, attendu 5", c.subs)
	}
}

func TestListesSerrees(t *testing.T) {
	src := strings.Join([]string{
		"   a. Security Protocols -- Authentication Header (AH) and",
		"      Encapsulating Security Payload (ESP)",
		"   b. Security Associations -- what they are and how they work",
		"",
		"   1.   which attacks are out of scope (and why!)",
		"   2.   which attacks are in-scope",
		"   2.1  and the protocol is susceptible to",
	}, "\n")
	c := &converter{}
	got := strings.Join(c.blocks(groups(strings.Split(src, "\n")), 3), "\n")
	for _, want := range []string{
		"- a. Security Protocols -- Authentication Header (AH) and Encapsulating Security Payload (ESP)\n\n- b. Security Associations",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("liste serrée : %q absent de\n%s", want, got)
		}
	}
	// « 2.1 » n'est pas recollé à l'élément 2.
	if strings.Contains(got, "in-scope 2.1") {
		t.Errorf("sous-numéro recollé :\n%s", got)
	}
}

func TestReferencesSerie(t *testing.T) {
	cases := map[string]string{
		`"Deprecating TLS 1.0 and TLS 1.1", BCP 195, RFC 8996, March 2021, <https://www.rfc-editor.org/info/rfc8996>. Sheffer, Y., Saint-Andre, P., and T. Fossati, "Recommendations", BCP 195, RFC 9325.`: `"Deprecating TLS 1.0 and TLS 1.1", BCP 195, RFC 8996, March 2021, <https://www.rfc-editor.org/info/rfc8996>. "Recommendations", BCP 195, RFC 9325.`,
		`"MIME Part Four", BCP 13, RFC 4289, December 2005. Freed, N., Klensin, J., and T. Hansen, "Media Type Specifications", BCP 13, RFC 6838.`:                                                         `"MIME Part Four", BCP 13, RFC 4289, December 2005. "Media Type Specifications", BCP 13, RFC 6838.`,
		`Stevens, M., Sotirov, A., Osvik, D., and B. de Weger. Short chosen-prefix collisions for MD5. Crypto 2009.`:                                                                                       `Short chosen-prefix collisions for MD5. Crypto 2009.`,
		`B. den Boer and A. Bosselaers. An attack on the last two rounds of MD4.`:                                                                                                                          `An attack on the last two rounds of MD4.`,
	}
	for in, want := range cases {
		if got := stripAuthors(in); got != want {
			t.Errorf("stripAuthors(%q) = %q, attendu %q", in, got, want)
		}
	}

	src := strings.Join([]string{
		"   [BCP195]   Moriarty, K. and S. Farrell, \"Deprecating TLS 1.0 and TLS",
		"              1.1\", BCP 195, RFC 8996, March 2021.",
		"   [RFC3553]  Mealling, M., \"An IETF URN Sub-namespace\", BCP 73,",
		"              RFC 3553, June 2003.",
		"   [RFC5785]  Nottingham, M. and E. Hammer-Lahav, \"Defining",
		"              Well-Known URIs\", RFC 5785, April 2010.",
		"",
		"   KERBEROS]  Kohl, J. and C. Neuman, \"The Kerberos Network",
		"              Authentication Service (V5)\", RFC 1510, September 1993.",
		"",
		"   [SSALMOdeW2009]",
		"                 Stevens, M. and B. de Weger.  Short chosen-",
		"                 prefix collisions for MD5, Crypto 2009.",
	}, "\n")
	c := &converter{refs: true, opts: ConvertOptions{Entrees: map[int]bool{8996: true, 5785: true}}}
	got := strings.Join(c.blocks(groups(strings.Split(src, "\n")), 3), "\n")
	for _, want := range []string{
		`- [BCP195] "Deprecating TLS 1.0 and TLS 1.1", BCP 195, RFC 8996, March 2021. Entrée de la base : [RFC 8996](../10-referentiels/rfc-8996.md).`,
		`- [RFC3553] "An IETF URN Sub-namespace", BCP 73, RFC 3553, June 2003.`,
		`- [RFC5785] "Defining Well-Known URIs", RFC 5785, April 2010. Entrée de la base : [RFC 5785](../10-referentiels/rfc-5785.md).`,
		`- KERBEROS] "The Kerberos Network Authentication Service (V5)", RFC 1510, September 1993.`,
		`- [SSALMOdeW2009] Short chosen-prefix collisions for MD5, Crypto 2009.`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("références : %q absent de\n%s", want, got)
		}
	}
}

// TestRelations : « Updates », « Obsoletes » et « Updated by », lus dans
// rfc-index.txt ou, à défaut, dans l'en-tête.
func TestRelations(t *testing.T) {
	data, err := os.ReadFile("testdata/rfc-index.txt")
	if err != nil {
		t.Fatal(err)
	}
	m := ParseIndex(string(data))[9325]
	if fmt.Sprint(m.MetAJour, m.Remplace, m.MiseAJourPar) != "[5288 6066] [7525] [9852 10015]" {
		t.Errorf("index 9325 : %v %v %v", m.MetAJour, m.Remplace, m.MiseAJourPar)
	}
	if m := ParseIndex(string(data))[1035]; fmt.Sprint(m.Remplace) != "[882 883 973]" || len(m.MiseAJourPar) < 20 {
		t.Errorf("index 1035 : %v, %d mises à jour", m.Remplace, len(m.MiseAJourPar))
	}
	h := metaFromHeader(9325, "Request for Comments: 9325                                        Intuit\nObsoletes: 7525                                              Independent\nUpdates: 5288, 6066                                           T. Fossati\n")
	if fmt.Sprint(h.MetAJour, h.Remplace, h.MiseAJourPar) != "[5288 6066] [7525] []" {
		t.Errorf("en-tête 9325 : %v %v %v", h.MetAJour, h.Remplace, h.MiseAJourPar)
	}
	if h := metaFromHeader(1035, "Obsoletes: RFCs 882, 883, 973\n"); fmt.Sprint(h.Remplace) != "[882 883 973]" {
		t.Errorf("en-tête 1035 : %v", h.Remplace)
	}
}
