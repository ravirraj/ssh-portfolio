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
				Overview: "Go 1.26+ CLI audio fingerprinting engine supporting track indexing (add/youtube), clip matching, and live microphone capture via PulseAudio.",
				Year:     "2026",
				Role:     "Creator",
				Category: "Systems",
				Featured: true,
				Order:    1,
				Stack:    []string{"Go", "FFmpeg", "STFT", "Signal Processing"},
				Metrics: []Metric{
					{Label: "Hash Lookup Latency", Value: "0.12 ms"},
					{Label: "Test Index", Value: "50 songs"},
					{Label: "Fingerprints", Value: "10,000"},
				},
				RepoURL: "https://github.com/ravirraj/echoId",
				Problem: "Identifying a song from a noisy, few-second audio clip requires extracting robust spectral landmarks and matching them against thousands of stored fingerprints quickly.",
				Pipeline: []string{
					"Audio input (file / mic / yt-dlp)",
					"FFmpeg mono decoding",
					"STFT spectrogram (Hann window)",
					"Spectral peak extraction",
					"Landmark hashing (f1, f2, Δt, t)",
					"In-memory offset voting",
				},
				TechnicalApproach: []string{
					"Spectral Peak Extraction: Decoded audio to mono via FFmpeg, computed STFT spectrograms with a Hann window, and extracted local maxima across time-frequency windows.",
					"Hash-Indexed Landmark Matching: Paired anchor and target peaks into compact (freq1, freq2, Δt, anchorTime) hashes stored in an in-memory index and matched queries by voting on consistent time offsets.",
					"Benchmarked Matching Speed: Measured in-memory fingerprint hash lookup / matching at 0.12 ms per query across a test index of 50 songs (10,000 fingerprints).",
				},
				KeyDecisions: []string{
					"Used landmark peak-pair hashing with time-offset voting instead of raw waveform comparison for noise resilience.",
					"Separated FFmpeg audio decoding from the in-memory hash index so matching stays deterministic and fast.",
					"Verified with 27 unit tests under Go's -race detector alongside benchmark targets.",
				},
				BenchmarkNote: "Benchmark measures in-memory fingerprint hash lookup / matching only (0.12 ms per query on 50 songs / 10,000 fingerprints)—not full FFmpeg decoding, STFT computation, microphone capture, or end-to-end identification latency.",
			},
			{
				Slug:     "inkrush",
				Title:    "InkRush",
				Tagline:  "Real-time multiplayer drawing game with synchronized canvases, rooms, scoring, and timed turns.",
				Overview: "Real-time multiplayer drawing and guessing game built with a Go + Gin WebSocket backend and a React + Vite HTML5 Canvas client.",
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
				Pipeline: []string{
					"HTML5 Canvas stroke",
					"Normalized coordinates",
					"WebSocket frame",
					"Per-client rate limiter",
					"Mutex-safe room broadcast",
				},
				TechnicalApproach: []string{
					"Synchronized Game Rooms: Built room lifecycle, word selection, turn timers, and live scoreboards in Go + Gin with normalized HTML5 Canvas stroke coordinates.",
					"Session-Based Reconnection: Used high-entropy session IDs to restore game progress, scores, and active canvas strokes when players reconnect.",
					"Concurrency & Flood Protection: Guarded shared room state with mutexes, handled active-drawer disconnects with instant turn transitions, and enforced per-client WebSocket rate limits.",
				},
				KeyDecisions: []string{
					"Normalized stroke coordinates against canvas bounds so drawings render consistently across different screen sizes.",
					"Replaced predictable identifiers with high-entropy session IDs for reconnect safety.",
					"Added per-client WebSocket rate limiting to drop message floods before they reach room broadcast.",
				},
			},
			{
				Slug:     "terminal-chat",
				Title:    "Terminal Chat",
				Tagline:  "Concurrent TCP chat server with private messages, group rooms, offline delivery, and end-to-end encryption.",
				Overview: "Go TCP chat server and Bubble Tea IRC-style terminal client (plus --cli mode) with end-to-end encryption and SQLite offline queues.",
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
				Pipeline: []string{
					"Client message",
					"RSA-2048 / AES-256-GCM",
					"4-byte length prefix + JSON",
					"Concurrent TCP server",
					"SQLite offline queue",
				},
				TechnicalApproach: []string{
					"Length-Prefixed TCP Framing: Designed a 4-byte length-prefixed binary framing protocol carrying JSON envelopes so concurrent goroutines parse boundaries deterministically.",
					"Hybrid End-to-End Encryption: Implemented RSA-2048 key pairs paired with AES-256-GCM authenticated encryption so the server never sees plaintext.",
					"Offline Delivery & Rate Limiting: Persisted users (bcrypt + session tokens), rooms, presence/typing indicators, and offline message queues in SQLite with per-client token-bucket rate limiting.",
				},
				KeyDecisions: []string{
					"Used explicit 4-byte length-prefixed framing over raw newline delimiters for deterministic binary/JSON parsing.",
					"Kept encryption end-to-end between clients so the relay server cannot read message payloads.",
					"Verified with 30+ unit tests under Go's -race detector alongside Docker and GitHub Actions CI.",
				},
			},
			{
				Slug:     "anatomy",
				Title:    "Anatomy",
				Tagline:  "Turns any public TypeScript or JavaScript repository into an interactive dependency map.",
				Overview: "Interactive repository dependency mapper that parses public TypeScript and JavaScript repositories directly from source and answers grounded structural questions.",
				Year:     "2026",
				Role:     "Creator",
				Category: "Full-Stack",
				Featured: true,
				Order:    4,
				Stack:    []string{"TypeScript", "JavaScript", "Next.js", "Supabase", "Clerk", "Gemini", "Docker"},
				Metrics: []Metric{
					{Label: "Scope", Value: "TS / JS"},
					{Label: "Graph", Value: "Source Imports"},
					{Label: "Setup", Value: "Docker / Cloud"},
				},
				RepoURL: "https://github.com/ravirraj/anatomy",
				Problem: "Codebases often accumulate structure that nobody on the team has read—files importing through three layers of re-exports, utilities that forty files depend on, or unreferenced modules.",
				Pipeline: []string{
					"Public GitHub repo URL",
					"TS / JS source parser",
					"Folder folding",
					"Import edge graph",
					"Grounded structural Q&A",
				},
				TechnicalApproach: []string{
					"Source Import Graph Parsing: Parses TypeScript and JavaScript source from a public GitHub repository URL, folds files into folders, and draws imports as edges.",
					"Grounded Structural Q&A: Answers architectural questions directly from the parsed import graph without guessing connections between files.",
					"Flexible Local & Cloud Setup: Supports local Supabase via Docker Compose or hosted Supabase, authenticated with Clerk and configured with Gemini.",
				},
				KeyDecisions: []string{
					"Derived dependency edges directly from parsed source imports rather than heuristic LLM guesses.",
					"Folded file-level graphs into folder hierarchies so large repositories remain navigable.",
					"Supported both local Docker Compose Supabase and hosted Supabase workflows.",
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
						Status:      "Merged",
						URL:         "https://github.com/answerLoops/answerLoops/pull/745",
						MergedAt:    "Dec 2, 2026",
						Description: "Added GitHub OAuth sign-in alongside Google, gated on environment credentials and requiring a verified primary GitHub email before resolving or creating an account.",
						Problem:     "Users needed GitHub OAuth sign-in alongside Google without allowing unverified GitHub emails to hijack or create accounts.",
						Changes: []string{
							"Added GitHub OAuth provider configuration gated on environment credentials.",
							"Enforced verified primary GitHub email checks prior to account lookup or creation.",
						},
						Significance: "Expanded authentication options safely while preserving strict email-verification guarantees across providers.",
					},
					{
						Number:      701,
						Title:       "Activity breakdown & filtering",
						Status:      "Merged",
						URL:         "https://github.com/answerLoops/answerLoops/pull/701",
						MergedAt:    "Nov 24, 2026",
						Description: "Added channel breakdown chips to the dashboard Activity panel and a matching channel filter on the tickets view so teams can jump straight to unseen replies by source.",
						Problem:     "Support teams could see total unseen activity on the dashboard but could not filter or jump directly to unseen replies by source channel.",
						Changes: []string{
							"Added per-channel breakdown chips to the dashboard Activity panel.",
							"Wired a matching channel filter into the tickets view for direct navigation.",
						},
						Significance: "Reduced triage friction for teams monitoring Discord, GitHub, and Slack queues in one workspace.",
					},
					{
						Number:      653,
						Title:       "Transaction-safe bulk ticket updates",
						Status:      "Merged",
						URL:         "https://github.com/answerLoops/answerLoops/pull/653",
						MergedAt:    "Nov 22, 2026",
						Description: "Built a transactional PostgreSQL bulk action with inline confirmation, Escape/focus handling, and duplicate-submit protection to mark unseen tickets as seen without dropping newer replies.",
						Problem:     "Marking many unseen tickets as seen risked race conditions with newly arriving replies and accidental double submissions.",
						Changes: []string{
							"Implemented a transactional PostgreSQL bulk update that avoids dropping newer replies.",
							"Added inline confirmation, Escape/focus keyboard handling, and duplicate-submit guards.",
						},
						Significance: "Prevented silent data races during bulk triage while improving keyboard accessibility.",
					},
					{
						Number:      637,
						Title:       "Dashboard activity preview",
						Status:      "Merged",
						URL:         "https://github.com/answerLoops/answerLoops/pull/637",
						MergedAt:    "Nov 20, 2026",
						Description: "Updated the dashboard Activity panel to start collapsed while keeping the unseen count visible, revealing a five-ticket preview on demand without extra fetches.",
						Problem:     "An always-expanded Activity panel added dashboard noise even when users only needed the unseen count or a quick preview.",
						Changes: []string{
							"Changed the Activity panel default state to collapsed while retaining the unseen count.",
							"Revealed a five-ticket preview on demand without triggering additional network fetches.",
						},
						Significance: "Kept the dashboard compact and responsive without sacrificing immediate visibility into unseen tickets.",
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
						Status:      "Merged",
						URL:         "https://github.com/oxynote/oxynote/pull/605",
						MergedAt:    "Dec 10, 2026",
						Description: "Revalidated realtime WebSocket sessions when their stored expiry is reached so expired sessions cannot continue modifying documents, updating connection context on renewal without extending lifetime.",
						Problem:     "Long-lived WebSocket connections could continue modifying documents after their stored session expiry had elapsed.",
						Changes: []string{
							"Added session revalidation checks when stored expiry is reached on active WebSocket connections.",
							"Updated connection context on renewal without silently extending session lifetime.",
						},
						Significance: "Closed a session-expiry enforcement gap on realtime collaborative editing connections.",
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
				Label: "Backend",
				Items: []string{"Node.js", "Express.js", "Gin", "REST APIs", "WebSockets"},
			},
			{
				Label: "Frontend",
				Items: []string{"React", "Next.js", "HTML", "CSS", "Tailwind CSS"},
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
