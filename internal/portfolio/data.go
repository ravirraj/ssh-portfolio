package portfolio

// Default returns the authoritative static portfolio data sourced from
// https://github.com/ravirraj/portfolio and https://ravirraj.dev.
func Default() Portfolio {
	return Portfolio{
		Overview: Overview{
			Name:         "Raviraj Patil",
			Monogram:     "RP",
			Role:         "Computer Engineering Undergrad · Full-Stack & Systems",
			HeadlineLead: "I build fast backends, real-time apps,",
			HeadlineRest: "and clean web interfaces.",
			Bio:          "Computer Engineering student in Pune (Expected 2027) building concurrent Go systems, TypeScript web apps, and contributing to open source.",
			About: []string{
				"I'm a Computer Engineering undergraduate at Savitribai Phule Pune University (SGPA 9.4/10 in Sem 6) focused on backend systems in Go and full-stack web products with TypeScript, Next.js, and PostgreSQL.",
				"I actively contribute to open source (merged PRs #637, #653, #745 on answerLoops) and enjoy building things from first principles—like audio fingerprinting engines, multiplayer WebSocket servers, and encrypted TCP chat.",
			},
			Availability: Availability{
				Active: true,
				Label:  "Open to internships & full-time roles",
			},
			Location:       "Pune, Maharashtra",
			Email:          "ravirrajpatil@gmail.com",
			GitHubUsername: "ravirraj",
			SiteURL:        "https://ravirraj.dev",
		},
		Projects: []Project{
			{
				Slug:     "echoid",
				Title:    "EchoID",
				Tagline:  "Audio fingerprinting engine that identifies songs from short audio clips or microphone recordings.",
				Year:     "2026",
				Role:     "Creator",
				Category: "Systems",
				Featured: true,
				Order:    1,
				Stack:    []string{"Go", "FFmpeg", "Signal Processing"},
				Metrics: []Metric{
					{Label: "Hash Lookup Latency", Value: "0.12 ms"},
					{Label: "Test Index", Value: "50 songs"},
					{Label: "Fingerprints", Value: "10,000"},
				},
				RepoURL: "https://github.com/ravirraj/echoId",
				Problem: "Identifying a song from a noisy, few-second audio clip requires extracting robust spectral landmarks and matching them against thousands of stored fingerprints quickly.",
				TechnicalApproach: []string{
					"Spectral Peak Extraction: Decoded audio inputs via FFmpeg and extracted prominent frequency peaks across time-frequency windows.",
					"Hash-Indexed Landmark Matching: Paired anchor and target peaks into compact hashes stored in an in-memory index for fast lookup.",
					"Benchmarked Matching Speed: Measured in-memory fingerprint hash lookup / matching at 0.12 ms per query across a test index of 50 songs (10,000 fingerprints).",
				},
				BenchmarkNote: "Benchmark measures in-memory index matching only—not full FFmpeg decoding, STFT computation, or end-to-end audio identification latency.",
			},
			{
				Slug:     "inkrush",
				Title:    "InkRush",
				Tagline:  "Real-time multiplayer drawing game with synchronized canvases, rooms, scoring, and timed turns.",
				Year:     "2026",
				Role:     "Full-Stack Engineer",
				Category: "Full-Stack",
				Featured: true,
				Order:    2,
				Stack:    []string{"Go", "Gin", "React", "WebSockets"},
				Metrics: []Metric{
					{Label: "Transport", Value: "WebSockets"},
					{Label: "Concurrency", Value: "Mutex-safe"},
					{Label: "Reconnect", Value: "Session IDs"},
				},
				RepoURL: "https://github.com/ravirraj/inkRush",
				Problem: "Browser-based multiplayer drawing games break easily when players disconnect mid-round or flood WebSocket connections with rapid stroke events.",
				TechnicalApproach: []string{
					"Synchronized Game Rooms: Built room lifecycle, turn timers, word selection, and live scoring in Go + Gin with a responsive React canvas client.",
					"Session-Based Reconnection: Used persistent session IDs to restore game progress, scores, and active canvas strokes when players reconnect.",
					"Concurrency & Flood Protection: Guarded shared room state with mutexes and enforced per-client WebSocket rate limits.",
				},
			},
			{
				Slug:     "terminal-chat",
				Title:    "Terminal Chat",
				Tagline:  "Concurrent TCP chat server with private messages, group rooms, offline delivery, and end-to-end encryption.",
				Year:     "2025",
				Role:     "Systems Engineer",
				Category: "Systems",
				Featured: true,
				Order:    3,
				Stack:    []string{"Go", "TCP", "SQLite", "RSA / AES-GCM"},
				Metrics: []Metric{
					{Label: "Key Exchange", Value: "RSA-2048"},
					{Label: "Cipher", Value: "AES-256-GCM"},
					{Label: "Storage", Value: "SQLite"},
				},
				RepoURL: "https://github.com/ravirraj/shat",
				Problem: "Raw TCP streams do not preserve message boundaries, and concurrent terminal clients need reliable framing, offline message persistence, and strong transport encryption.",
				TechnicalApproach: []string{
					"Length-Prefixed TCP Framing: Designed a binary length-prefixed protocol so concurrent goroutines parse message boundaries deterministically.",
					"Hybrid Encryption: Implemented RSA-2048 key exchange paired with AES-256-GCM authenticated message encryption.",
					"Offline Delivery: Persisted private messages and group room history in SQLite so offline recipients receive queued messages on reconnect.",
				},
			},
			{
				Slug:     "anatomy",
				Title:    "Anatomy",
				Tagline:  "Turns any public TypeScript or JavaScript repository into an interactive dependency map.",
				Year:     "2026",
				Role:     "Creator",
				Category: "Full-Stack",
				Featured: true,
				Order:    4,
				Stack:    []string{"TypeScript", "JavaScript", "Next.js", "Supabase", "Clerk", "Gemini", "Docker"},
				Metrics: []Metric{
					{Label: "Scope", Value: "TS / JS"},
					{Label: "Graph", Value: "Import AST"},
					{Label: "Setup", Value: "Docker / Cloud"},
				},
				RepoURL: "https://github.com/ravirraj/anatomy",
				Problem: "Codebases often accumulate structure that nobody on the team has read—files importing through three layers of re-exports, utilities that forty files depend on, or unreferenced modules. Anatomy surfaces real import graphs directly from source rather than relying on heuristic guesses.",
				TechnicalApproach: []string{
					"Source Import Graph Parsing: Parses TypeScript and JavaScript source from a public GitHub repository URL, folds files into folders, and draws imports as edges.",
					"Grounded Structural Q&A: Answers architectural questions directly from the parsed import graph without guessing connections between files.",
					"Flexible Local & Cloud Setup: Supports local Supabase via Docker Compose or hosted Supabase, with Clerk authentication and Gemini integration.",
				},
			},
		},
		OpenSource: []Contribution{
			{
				Company:        "answerLoops",
				RepoURL:        "https://github.com/answerLoops/answerLoops",
				Role:           "Open Source Contributor",
				Period:         "Nov — Dec 2026",
				ProductSummary: "AI-powered community Q&A and support platform connecting Discord, GitHub, and Slack.",
				Stack:          []string{"TypeScript", "Next.js", "PostgreSQL"},
				PRs: []PullRequest{
					{
						Number:      745,
						Title:       "GitHub authentication",
						URL:         "https://github.com/answerLoops/answerLoops/pull/745",
						MergedAt:    "Dec 2, 2026",
						Description: "Added GitHub OAuth sign-in alongside Google, gated on environment credentials and requiring a verified primary GitHub email before resolving or creating an account.",
					},
					{
						Number:      701,
						Title:       "Activity breakdown & filtering",
						URL:         "https://github.com/answerLoops/answerLoops/pull/701",
						MergedAt:    "Nov 24, 2026",
						Description: "Added channel breakdown chips to the dashboard Activity panel and a matching channel filter on the tickets view so teams can jump straight to unseen replies by source.",
					},
					{
						Number:      653,
						Title:       "Transaction-safe bulk ticket updates",
						URL:         "https://github.com/answerLoops/answerLoops/pull/653",
						MergedAt:    "Nov 22, 2026",
						Description: "Built a transactional PostgreSQL bulk action with inline confirmation, Escape/focus handling, and duplicate-submit protection to mark unseen tickets as seen without dropping newer replies.",
					},
					{
						Number:      637,
						Title:       "Dashboard activity preview",
						URL:         "https://github.com/answerLoops/answerLoops/pull/637",
						MergedAt:    "Nov 20, 2026",
						Description: "Updated the dashboard Activity panel to start collapsed while keeping the unseen count visible, revealing a five-ticket preview on demand without extra fetches.",
					},
				},
			},
			{
				Company:        "Oxynote",
				RepoURL:        "https://github.com/oxynote/oxynote",
				Role:           "Open Source Contributor",
				Period:         "Dec 2026",
				ProductSummary: "Open-source technical wiki connected directly to the systems it documents.",
				Stack:          []string{"TypeScript", "WebSockets", "Session Auth"},
				PRs: []PullRequest{
					{
						Number:      605,
						Title:       "Real-time session revalidation",
						URL:         "https://github.com/oxynote/oxynote/pull/605",
						MergedAt:    "Dec 10, 2026",
						Description: "Revalidated realtime WebSocket sessions when their stored expiry is reached so expired sessions cannot continue modifying documents, updating connection context on renewal without extending lifetime.",
					},
				},
			},
		},
		Stack: []StackGroup{
			{
				Label: "Languages",
				Items: []string{"Go", "JavaScript", "TypeScript", "SQL"},
			},
			{
				Label: "Frontend",
				Items: []string{"React", "Next.js", "HTML", "CSS", "Tailwind CSS"},
			},
			{
				Label: "Backend",
				Items: []string{"Node.js", "Express.js", "Gin", "REST APIs", "WebSockets"},
			},
			{
				Label: "Databases & Tools",
				Items: []string{"PostgreSQL", "MongoDB", "SQLite", "Docker", "Linux", "Git"},
			},
		},
		Resume: Resume{
			Education: Education{
				School:   "CAYMET's Siddhant College of Engineering, Sudumbare",
				Monogram: "SPPU",
				Degree:   "B.E. in Computer Engineering · Avg SGPA 8.0/10 (Sem 6: 9.4/10)",
				Location: "Savitribai Phule Pune University",
				Period:   "Expected 2027",
			},
			Leadership: Leadership{
				Title:  "Technical In-Charge, College TechFest",
				Detail: "Coordinated coding competitions and technical workshops.",
			},
		},
		Links: []Link{
			{Label: "Website", URL: "https://ravirraj.dev"},
			{Label: "GitHub", URL: "https://github.com/ravirraj"},
			{Label: "LinkedIn", URL: "https://linkedin.com/in/ravirraj"},
			{Label: "Email", URL: "mailto:ravirrajpatil@gmail.com"},
		},
	}
}

// Load returns the validated static portfolio data.
func Load() (Portfolio, error) {
	p := Default()
	if err := p.Validate(); err != nil {
		return Portfolio{}, err
	}
	return p, nil
}
