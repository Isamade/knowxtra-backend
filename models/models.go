package models

// Quote represents a quote of wisdom.
type Quote struct {
	Text   string `json:"text"`
	Author string `json:"author"`
	Title  string `json:"title"`
}

// Article represents a blog post or insight article.
type Article struct {
	ID       int      `json:"id"`
	Category string   `json:"category"`
	Title    string   `json:"title"`
	Author   string   `json:"author"`
	Date     string   `json:"date"`
	Image    string   `json:"img"`
	Excerpt  string   `json:"excerpt"`
	Content  []string `json:"content"`
}

// Event represents an educational cohort, workshop, or seminar.
type Event struct {
	ID            int      `json:"id"`
	Date          string   `json:"date"`
	Month         string   `json:"month"`
	Day           string   `json:"day"`
	Year          string   `json:"year"`
	Title         string   `json:"title"`
	Location      string   `json:"location"`
	Time          string   `json:"time"`
	Image         string   `json:"img"`
	Category      string   `json:"category"`
	Price         string   `json:"price"`
	Cost          string   `json:"cost"`
	Excerpt       string   `json:"excerpt"`
	Description   string   `json:"desc"`
	SeatsTotal    int      `json:"seatsTotal"`
	SeatsLeft     int      `json:"seatsLeft"`
	Attendees     []string `json:"attendees"`
	AttendeeCount int      `json:"attendeeCount"`
	Highlights    []string `json:"highlights"`
}
