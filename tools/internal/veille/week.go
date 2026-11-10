package veille

import (
	"fmt"
	"regexp"
	"strconv"
	"time"
)

// Paris est le fuseau de référence pour les semaines et les dates affichées.
var Paris = mustLoadLocation("Europe/Paris")

func mustLoadLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(fmt.Sprintf("fuseau %s introuvable : %v", name, err))
	}
	return loc
}

// Week est une semaine ISO, du lundi 00:00 (inclus) au lundi suivant 00:00
// (exclu), heure de Paris.
type Week struct {
	Year, Num  int
	Start, End time.Time
}

// String renvoie la forme AAAA-Sxx.
func (w Week) String() string { return fmt.Sprintf("%04d-S%02d", w.Year, w.Num) }

// Contains indique si t tombe dans la semaine.
func (w Week) Contains(t time.Time) bool { return !t.Before(w.Start) && t.Before(w.End) }

// Period renvoie « AAAA-MM-JJ → AAAA-MM-JJ » (du lundi au dimanche).
func (w Week) Period() string {
	return w.Start.Format(time.DateOnly) + " → " + w.End.AddDate(0, 0, -1).Format(time.DateOnly)
}

// weekFromMonday construit la semaine qui commence au lundi donné (heure de Paris).
func weekFromMonday(monday time.Time) Week {
	y, n := monday.ISOWeek()
	return Week{Year: y, Num: n, Start: monday, End: monday.AddDate(0, 0, 7)}
}

// mondayOf renvoie le lundi 00:00 (Paris) de la semaine qui contient t.
func mondayOf(t time.Time) time.Time {
	t = t.In(Paris)
	day := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, Paris)
	return day.AddDate(0, 0, -((int(day.Weekday()) + 6) % 7))
}

// LastCompleteWeek renvoie la dernière semaine ISO complète avant now.
func LastCompleteWeek(now time.Time) Week {
	return weekFromMonday(mondayOf(now).AddDate(0, 0, -7))
}

var weekRe = regexp.MustCompile(`^(\d{4})-S(\d{2})$`)

// ParseWeek analyse une semaine ISO au format AAAA-Sxx.
func ParseWeek(s string) (Week, error) {
	m := weekRe.FindStringSubmatch(s)
	if m == nil {
		return Week{}, fmt.Errorf("semaine invalide %q : attendu AAAA-Sxx (ex. 2026-S45)", s)
	}
	year, _ := strconv.Atoi(m[1])
	num, _ := strconv.Atoi(m[2])
	// Le 4 janvier est toujours en semaine 1.
	monday := mondayOf(time.Date(year, time.January, 4, 12, 0, 0, 0, Paris)).AddDate(0, 0, 7*(num-1))
	w := weekFromMonday(monday)
	if num < 1 || w.Year != year || w.Num != num {
		return Week{}, fmt.Errorf("semaine invalide %q : l'année %d n'a pas de semaine %d", s, year, num)
	}
	return w, nil
}
