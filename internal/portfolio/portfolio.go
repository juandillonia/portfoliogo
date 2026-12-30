// Package portfolio maneja el contenido del sitio: experiencia, proyectos,
// hobbies, formación y habilidades.
package portfolio

// Text es un texto escrito en los dos idiomas del sitio.
type Text struct {
	Es string `json:"es"`
	En string `json:"en"`
}

// List es una lista escrita en los dos idiomas del sitio.
type List struct {
	Es []string `json:"es"`
	En []string `json:"en"`
}

// Portfolio es todo el contenido, tal como lo recibe el frontend.
type Portfolio struct {
	Profile     Profile      `json:"profile"`
	Experiences []Experience `json:"experiences"`
	Projects    []Project    `json:"projects"`
	Hobbies     []Hobby      `json:"hobbies"`
	Education   []Education  `json:"education"`
	Skills      []SkillGroup `json:"skills"`
}

type Profile struct {
	Name         string `json:"name"`
	Role         Text   `json:"role"`
	Location     Text   `json:"location"`
	Summary      Text   `json:"summary"`
	About        Text   `json:"about"`
	Languages    Text   `json:"languages"`
	Availability Text   `json:"availability"`
	LinkedIn     string `json:"linkedin" db:"linkedin"`
}

type Experience struct {
	ID         string `json:"id"`
	Company    string `json:"company"`
	Role       Text   `json:"role"`
	Period     Text   `json:"period"`
	Highlights List   `json:"highlights"`
	Tags       List   `json:"tags"`
}

type Project struct {
	ID          string `json:"id"`
	Name        Text   `json:"name"`
	Kind        Text   `json:"kind"`
	Tagline     Text   `json:"tagline"`
	Description Text   `json:"description"`
	Tags        List   `json:"tags"`
	URL         string `json:"url"`
}

type Hobby struct {
	ID string `json:"id"`
	// Patronus es el animal: stag, horse, fox, wolf, hare o cat.
	Patronus    string `json:"patronus"`
	Name        Text   `json:"name"`
	Description Text   `json:"description"`
}

type Education struct {
	ID     string `json:"id"`
	Title  Text   `json:"title"`
	Place  string `json:"place"`
	Period Text   `json:"period"`
}

type SkillGroup struct {
	ID    string `json:"id"`
	Name  Text   `json:"name"`
	Items List   `json:"items"`
}
