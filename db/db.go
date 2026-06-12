package db

import (
	"context"
	"log"
	"os"
	"time"

	"knowxtra-backend/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"golang.org/x/crypto/bcrypt"
)

var DB *mongo.Database

// ConnectDB establishes a connection to MongoDB
func ConnectDB() {
	mongoURI := os.Getenv("MONGO_URI")
	if mongoURI == "" {
		mongoURI = "mongodb://localhost:27017/knowxtra"
	}

	log.Printf("Connecting to MongoDB at %s...", mongoURI)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}

	// Ping the database
	err = client.Ping(ctx, nil)
	if err != nil {
		log.Fatalf("Failed to ping MongoDB: %v", err)
	}

	DB = client.Database("knowxtra")
	log.Println("Successfully connected to MongoDB!")

	// Seed database collections
	SeedDatabase()
}

// SeedDatabase inserts fallback mock data if collections are empty
func SeedDatabase() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 1. Seed Admin Account
	adminColl := DB.Collection("admins")
	count, err := adminColl.CountDocuments(ctx, bson.M{})
	if err == nil && count == 0 {
		hash, err := bcrypt.GenerateFromPassword([]byte("Password123!"), bcrypt.DefaultCost)
		if err == nil {
			adminUser := models.Admin{
				Username:     "admin",
				PasswordHash: string(hash),
			}
			_, _ = adminColl.InsertOne(ctx, adminUser)
			log.Println("Seeded default admin account (username: admin, password: Password123!)")
		}
	}

	// 2. Seed Quotes
	quotesColl := DB.Collection("quotes")
	count, err = quotesColl.CountDocuments(ctx, bson.M{})
	if err == nil && count == 0 {
		quotes := []interface{}{
			models.Quote{ID: 1, Text: "The important thing is not to stop questioning. Curiosity has its own reason for existence.", Author: "Albert Einstein", Title: "Theoretical Physicist"},
			models.Quote{ID: 2, Text: "There is no story that is not true. The story-teller is the memory of the people.", Author: "Chinua Achebe", Title: "Novelist & Scholar"},
			models.Quote{ID: 3, Text: "The greatest threat to freedom is the absence of criticism.", Author: "Wole Soyinka", Title: "Nobel Laureate in Literature"},
			models.Quote{ID: 4, Text: "We face neither East nor West; we face forward.", Author: "Kwame Nkrumah", Title: "Statesman & Pan-Africanist"},
			models.Quote{ID: 5, Text: "The single story creates stereotypes, and the problem with stereotypes is not that they are untrue, but that they are incomplete.", Author: "Chimamanda Ngozi Adichie", Title: "Author & Feminist Icon"},
			models.Quote{ID: 6, Text: "Nothing in life is to be feared, it is only to be understood. Now is the time to understand more.", Author: "Marie Curie", Title: "Physicist & Nobel Laureate"},
			models.Quote{ID: 7, Text: "If I have seen further it is by standing on the shoulders of Giants.", Author: "Sir Isaac Newton", Title: "Mathematician & Physicist"},
			models.Quote{ID: 8, Text: "We must encourage our youth to seek knowledge not just for livelihood, but for progressive service.", Author: "Grace Alele-Williams", Title: "Pioneering Mathematician & Educator"},
		}
		_, _ = quotesColl.InsertMany(ctx, quotes)
		log.Println("Seeded quotes collection successfully")
	}

	// 3. Seed Articles
	articlesColl := DB.Collection("articles")
	count, err = articlesColl.CountDocuments(ctx, bson.M{})
	if err == nil && count == 0 {
		articles := []interface{}{
			models.Article{
				ID:       1,
				Category: "Leadership",
				Title:    "The Future of Corporate Capacity",
				Author:   "Dr. Chidi Nnamdi",
				Date:     "May 28, 2026",
				Image:    "https://images.unsplash.com/photo-1540575467063-178a50c2df87",
				Excerpt:  "A deep dive into how AI and modern learning are reshaping corporate structures across Africa.",
				Content: []string{
					"In the contemporary landscape of global enterprise, the concept of corporate capacity is undergoing a paradigm shift. Traditional models focused on standardized competencies are no longer sufficient to navigate the rapid evolution of technology and socio-political dynamics.",
					"To raise corporate performance to global standards, African organizations must implement continuous learning architectures driven by collaborative technology. This means transitioning from passive seminar styles to active capacity development where employees directly apply learnings to high-impact workflows.",
					"Moreover, the integration of Artificial Intelligence (AI) into daily corporate activities offers an unprecedented boost in operational efficiency. Far from rendering human talent redundant, AI empowers capacity planners and executives to make highly informed, data-driven decisions that generate lasting economic and social value.",
				},
			},
			models.Article{
				ID:       2,
				Category: "Governance",
				Title:    "Effective Systems for Progressive Leadership",
				Author:   "Prof. Folake Alao",
				Date:     "April 19, 2026",
				Image:    "https://images.unsplash.com/photo-1573164713988-8665fc963095",
				Excerpt:  "Bridging the gap between citizens and administrators to build lasting intellectual infrastructure.",
				Content: []string{
					"Good governance is not merely an administrative ideal; it is the cornerstone of sustainable developmental initiatives. To achieve lasting progressive change, modern institutions require bridges of absolute transparency between citizen advocates and policy makers.",
					"Through strategic capacity building, public administrators can develop the necessary political and social frameworks to raise governmental efficiency to global standards. This requires standardizing policy feedback loops and standardizing digital access to public archives.",
					"When public institutions leverage networks of top-notch corporate experts, the resulting social value creates a resilient, high-trust ecosystem that naturally facilitates long-term civic engagement and political stability.",
				},
			},
			models.Article{
				ID:       3,
				Category: "Capacity",
				Title:    "Fostering Innovation in Nigerian Institutions",
				Author:   "Engr. Tunde Bakare",
				Date:     "March 22, 2026",
				Image:    "https://images.unsplash.com/photo-1531482615713-2afd69097998",
				Excerpt:  "Critical analysis of building technological frameworks to meet global engineering standards.",
				Content: []string{
					"Innovation within institutional frameworks is often met with resistance due to legacy configurations. However, building robust capacity means designing technical frameworks that naturally accommodate progressive technological integration.",
					"By focusing strategic investments on digital skills, engineering infrastructure, and collaborative networks, Nigerian corporate bodies can establish a leadership pipeline capable of driving high-end technological outputs.",
					"We are at a unique juncture where the adoption of standard cloud architectures and modern data solutions can rapidly close the operational gap, raising standard industry profiles to elite global benchmarks.",
				},
			},
			models.Article{
				ID:       4,
				Category: "Education",
				Title:    "Modern Curation & Digital Library Systems",
				Author:   "Mrs. Amara Okafor",
				Date:     "February 10, 2026",
				Image:    "https://images.unsplash.com/photo-1507842217343-583bb7270b66",
				Excerpt:  "Exploring the evolution of resource management, digital curation, and modern libraries.",
				Content: []string{
					"The digital age has transformed library services from static archives of physical volumes to active, high-impact networks of dynamic global knowledge curation.",
					"Modern university and corporate libraries must deploy intelligent metadata extraction and cloud retrieval layers to support researchers on-demand. Digital resource standardisation ensures that knowledge remains accessible and organized across institutions.",
					"By providing self-service academic portals and digital research repositories, educational institutions can drastically enhance student onboarding pipelines and empower the next generation of intellectual leaders.",
				},
			},
		}
		_, _ = articlesColl.InsertMany(ctx, articles)
		log.Println("Seeded articles collection successfully")
	}

	// 4. Seed Events
	eventsColl := DB.Collection("events")
	count, err = eventsColl.CountDocuments(ctx, bson.M{})
	if err == nil && count == 0 {
		events := []interface{}{
			models.Event{
				ID:            1,
				Date:          "OCT 24",
				Month:         "OCT",
				Day:           "24",
				Year:          "2026",
				Title:         "Global Leadership Summit",
				Location:      "Eko Hotels & Suites, Victoria Island, Lagos, NG",
				Time:          "09:00 AM WAT",
				Image:         "https://images.unsplash.com/photo-1540575467063-178a50c2df87",
				Category:      "Leadership",
				Price:         "₦35,000",
				Cost:          "₦25,000",
				Excerpt:       "The flagship capacity development summit of the year. Join top-notch global executives, governmental heads, and business leaders as we outline strategic institutional guidelines to meet modern global benchmarks.",
				Description:   "The flagship capacity development summit of the year. Join top-notch global executives, governmental heads, and business leaders as we outline strategic institutional guidelines to meet modern global benchmarks.",
				SeatsTotal:    50,
				SeatsLeft:     12,
				Attendees: []string{
					"https://images.unsplash.com/photo-1507679799987-c73779587ccf?auto=format&fit=crop&w=80&h=80&q=80",
					"https://images.unsplash.com/photo-1573496359142-b8d87734a5a2?auto=format&fit=crop&w=80&h=80&q=80",
					"https://images.unsplash.com/photo-1534528741775-53994a69daeb?auto=format&fit=crop&w=80&h=80&q=80",
					"https://images.unsplash.com/photo-1506794778202-cad84cf45f1d?auto=format&fit=crop&w=80&h=80&q=80",
				},
				AttendeeCount: 148,
				Highlights: []string{
					"Executive Networking session",
					"Keynote speech by Global Capacity Experts",
					"Panel discussions on African integration",
					"Interactive Masterclass workshops",
				},
			},
			models.Event{
				ID:            2,
				Date:          "NOV 12",
				Month:         "NOV",
				Day:           "12",
				Year:          "2026",
				Title:         "Capacity Seminar",
				Location:      "Transcorp Hilton, Abuja, NG",
				Time:          "10:30 AM WAT",
				Image:         "https://images.unsplash.com/photo-1517245386807-bb43f82c33c4",
				Category:      "Capacity Development",
				Price:         "Free Access",
				Cost:          "Free (Registration Required)",
				Excerpt:       "An intensive seminar designed to deliver advanced organizational restructuring models, modern digital curriculum resources, and progressive leadership capacity building.",
				Description:   "An intensive seminar designed to deliver advanced organizational restructuring models, modern digital curriculum resources, and progressive leadership capacity building.",
				SeatsTotal:    100,
				SeatsLeft:     24,
				Attendees: []string{
					"https://images.unsplash.com/photo-1519085360753-af0119f7cbe7?auto=format&fit=crop&w=80&h=80&q=80",
					"https://images.unsplash.com/photo-1580489944761-15a19d654956?auto=format&fit=crop&w=80&h=80&q=80",
					"https://images.unsplash.com/photo-1438761681033-6461ffad8d80?auto=format&fit=crop&w=80&h=80&q=80",
					"https://images.unsplash.com/photo-1472099645785-5658abf4ff4e?auto=format&fit=crop&w=80&h=80&q=80",
				},
				AttendeeCount: 312,
				Highlights: []string{
					"Strategic corporate capacity blueprints",
					"Digital repository development guides",
					"Workplace performance optimization",
					"Certificate of participation",
				},
			},
			models.Event{
				ID:            3,
				Date:          "DEC 05",
				Month:         "DEC",
				Day:           "05",
				Year:          "2026",
				Title:         "Executive Workshop",
				Location:      "Movenpick Ambassador Hotel, Accra, GH",
				Time:          "02:00 PM GMT",
				Image:         "https://images.unsplash.com/photo-1531482615713-2afd69097998",
				Category:      "Executive Masterclass",
				Price:         "₦70,000",
				Cost:          "₦70,000",
				Excerpt:       "Hands-on intensive masterclass tailored specifically for decision-makers in governance and executive corporate levels. Focuses on change management, modern governance models, and progressive structural pipelines.",
				Description:   "Hands-on intensive masterclass tailored specifically for decision-makers in governance and executive corporate levels. Focuses on change management, modern governance models, and progressive structural pipelines.",
				SeatsTotal:    30,
				SeatsLeft:     8,
				Attendees: []string{
					"https://images.unsplash.com/photo-1507679799987-c73779587ccf?auto=format&fit=crop&w=80&h=80&q=80",
					"https://images.unsplash.com/photo-1534528741775-53994a69daeb?auto=format&fit=crop&w=80&h=80&q=80",
					"https://images.unsplash.com/photo-1506794778202-cad84cf45f1d?auto=format&fit=crop&w=80&h=80&q=80",
					"https://images.unsplash.com/photo-1519085360753-af0119f7cbe7?auto=format&fit=crop&w=80&h=80&q=80",
				},
				AttendeeCount: 88,
				Highlights: []string{
					"Case study analysis on modern governance",
					"One-on-one consulting clinic",
					"Peer-to-peer benchmarking tools",
					"Digital executive resources toolkit",
				},
			},
		}
		_, _ = eventsColl.InsertMany(ctx, events)
		log.Println("Seeded events collection successfully")
	}

	// 5. Seed Products
	productsColl := DB.Collection("products")
	count, err = productsColl.CountDocuments(ctx, bson.M{})
	if err == nil && count == 0 {
		products := []interface{}{
			models.Product{
				ID:       1,
				Title:    "Leadership Journal Vol. 1",
				Price:    "₦49,900",
				RawPrice: 49900,
				Image:    "/images/leadership_journal.png",
				Desc:     "An exclusive, high-end editorial journal capturing pivotal leadership paradigms, executive research, and capacity blueprints tailored specifically for the progressive African corporate ecosystem.",
				Specs:    []string{"Premium Hardcover layout", "240 gold-rimmed archival pages", "Includes digital access pass", "Written by certified capacity experts"},
			},
			models.Product{
				ID:       2,
				Title:    "Corporate Strategy Guide",
				Price:    "₦59,900",
				RawPrice: 59900,
				Image:    "/images/strategy_guide.png",
				Desc:     "A highly actionable, strategic guide for modern corporate managers. Outlines institutional capacity audits, operational restructuring frameworks, and key performance pipelines to match international standards.",
				Specs:    []string{"Sleek modular layout", "Interactive strategy checklists", "Case studies from top African brands", "180 full-color pages"},
			},
			models.Product{
				ID:       3,
				Title:    "Capacity Masterclass Access",
				Price:    "₦199,000",
				RawPrice: 199000,
				Image:    "/images/masterclass_flyer.png",
				Desc:     "Lifetime premium digital credentials and pass keys for the flagship KnowXtra Online Academy. Delivers comprehensive, interactive modules designed to raise institutional performance to global benchmarks.",
				Specs:    []string{"24 detailed interactive video modules", "Direct cohort Slack community access", "Certificate signed by global advisors", "1-on-1 monthly strategic check-in"},
			},
		}
		_, _ = productsColl.InsertMany(ctx, products)
		log.Println("Seeded products collection successfully")
	}
}
