package main

import (
	"fmt"
	"maps"
	"slices"
)

// The groups of Group Mixer are the teams of the room. All team games use them and add to the same points, until somebody mixes again.
// A team is known by its name: no two in a room have the same one.

const (
	teamsMost = 9999 // Points of a team.
	teamsGame = 3    // For the team that wins a whole game.
)

func (r *Room) teams() []Group {
	if r.Groups == nil {
		return nil
	}
	return r.Groups.Groups
}

// team is the one with this name, or nil if it's gone.
func (r *Room) team(name string) *Group {
	teams := r.teams()
	if i := slices.IndexFunc(teams, func(t Group) bool { return t.Name == name }); i >= 0 {
		return &teams[i]
	}
	return nil
}

// gets gives points to a team, or takes them.
func (r *Room) gets(name string, points int) {
	if team := r.team(name); team != nil {
		team.Points = min(max(team.Points+points, 0), teamsMost)
	}
}

// joined are the teams with everybody who plays. Whoever isn't in one yet comes into the smallest.
func (r *Room) joined() []Group {
	teams := slices.Clone(r.teams())
	if len(teams) == 0 {
		return teams
	}
	plays, sizes := map[string]bool{}, make([]int, len(teams))
	pool := r.drawable()
	for _, id := range pool {
		plays[id] = true
	}
	in := map[string]bool{}
	for i, team := range teams {
		teams[i].IDs = slices.Clone(team.IDs)
		for _, id := range team.IDs {
			in[id] = true
			if plays[id] {
				sizes[i]++
			}
		}
	}
	for _, id := range pool {
		if !in[id] {
			smallest := slices.Index(sizes, slices.Min(sizes))
			teams[smallest].IDs = append(teams[smallest].IDs, id)
			sizes[smallest]++
		}
	}
	return teams
}

// gather puts whoever has come since the mixing into a team, for good.
func (r *Room) gather() {
	if r.Groups != nil {
		r.Groups.Groups = r.joined()
	}
}

// playing are those of a team who don't sit out.
func (r *Room) playing(team Group) []string {
	return slices.DeleteFunc(slices.Clone(team.IDs), func(id string) bool {
		m := r.member(id)
		return m == nil || !r.inDraws(m)
	})
}

// here are those of a team who can play right now.
func (r *Room) here(name string) []string {
	team := r.team(name)
	if team == nil {
		return nil
	}
	return slices.DeleteFunc(r.playing(*team), func(id string) bool { return !r.online(r.member(id)) })
}

// remixed tells the team games that their teams are gone.
func (r *Room) remixed() {
	for _, g := range r.started() {
		if g, ok := g.(interface{ remixed() }); ok {
			g.remixed()
		}
	}
}

// pair are two teams that play against each other: those with these names, or others if they're gone. They are empty if there aren't two.
func (r *Room) pair(names [2]string) [2]string {
	teams := r.teams()
	if len(teams) < 2 {
		return [2]string{}
	}
	for side := range names {
		if r.team(names[side]) != nil && names[0] != names[1] {
			continue
		}
		for _, team := range teams {
			if team.Name != names[1-side] {
				names[side] = team.Name
				break
			}
		}
	}
	return names
}

// challenge puts another team into a pair, instead of the one that was chosen first. It says no if there is nothing to change.
func (r *Room) challenge(names [2]string, name string) ([2]string, bool) {
	names = r.pair(names)
	if names[0] == "" || r.team(name) == nil || slices.Contains(names[:], name) {
		return names, false
	}
	return [2]string{names[1], name}, true
}

// enough says why these teams can't play, if they can't.
func (r *Room) enough(teams []Group, least int) error {
	if len(teams) < 2 {
		return oops("This needs at least two teams. Make them in Group Mixer.")
	}
	for _, team := range teams {
		if n := len(r.playing(team)); n < least {
			return oops(fmt.Sprintf("The %s don't have enough players: they need %d. Mix the teams again in Group Mixer.", team.Name, least))
		}
	}
	return nil
}

// award gives the points for a whole game to the best team, or to all of them that share the place.
func (r *Room) award(scores map[string]int) []string {
	scores = maps.Clone(scores)
	maps.DeleteFunc(scores, func(name string, _ int) bool { return r.team(name) == nil }) // They have left.
	won := best(scores)
	for _, name := range won {
		r.gets(name, teamsGame)
	}
	return won
}

// takeBack is for a game that ended too soon.
func (r *Room) takeBack(won []string) {
	for _, name := range won {
		r.gets(name, -teamsGame)
	}
}

// fresh draws one of those who are here. Everybody has a turn once before somebody has another one, and nobody has two in a row.
func fresh(here []string, had *[]string, last string) string {
	rest := slices.DeleteFunc(slices.Clone(here), func(id string) bool { return slices.Contains(*had, id) })
	if len(rest) == 0 {
		*had = slices.DeleteFunc(slices.Clone(*had), func(id string) bool { return slices.Contains(here, id) })
		if rest = without(here, last); len(rest) == 0 {
			rest = here
		}
	}
	id := rest[dice.IntN(len(rest))]
	*had = append(slices.Clone(*had), id)
	return id
}

// Turns are for games in which one team after the other plays, and one of it explains.
type Turns struct {
	Teams   []string // Their names, in the order of their turns.
	Team    string   // Whose turn it is.
	Speaker string
	Had     []string // Who has explained since everybody in their team had a turn.
}

// pass is for the next team that may play, and has enough people who are here. It says no if there is none, and changes nothing then.
func (t *Turns) pass(r *Room, least int, may func(name string) bool) bool {
	r.gather()
	last := slices.Index(t.Teams, t.Team)
	for i := range t.Teams {
		name := t.Teams[(last+1+i)%len(t.Teams)]
		if here := r.here(name); len(here) >= least && may(name) {
			t.Team = name
			t.Speaker = fresh(here, &t.Had, t.Speaker)
			return true
		}
	}
	return false
}

// other is for somebody who can't explain, or doesn't want to. They have their turn later.
func (t *Turns) other(r *Room) error {
	here := without(r.here(t.Team), t.Speaker)
	if len(here) == 0 {
		return oops("Nobody else in this team is here.")
	}
	skipped := t.Speaker
	t.Speaker = fresh(here, &t.Had, skipped)
	t.Had = without(t.Had, skipped)
	return nil
}

// list is never nil, because the pages can't count what isn't there.
func list[T any](all []T) []T {
	if all == nil {
		return []T{}
	}
	return all
}

var nobodyHere = oops("No team has two players who are here.")

func anyTeam(string) bool { return true }

// order is who plays when, by chance.
func order(teams []Group) Turns {
	names := []string{}
	for _, team := range teams {
		names = append(names, team.Name)
	}
	return Turns{Teams: shuffled(names)}
}

// best are those with the most points, in the order of their names. If nobody has any, nobody is the best.
func best(scores map[string]int) []string {
	most := 1
	for _, n := range scores {
		most = max(most, n)
	}
	return slices.DeleteFunc(slices.Sorted(maps.Keys(scores)), func(name string) bool { return scores[name] < most })
}
