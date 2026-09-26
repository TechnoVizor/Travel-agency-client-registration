package database

import (
	"encoding/json"

	"github.com/technovizor/travel-agency/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// cb builds one ContentBlock row from a { "<locale>": <value> } map. A
// locale missing here just falls back to "en" per key at read time (see
// handleMessages in httpapi/content.go).
func cb(ns, key string, values map[string]any) models.ContentBlock {
	b, _ := json.Marshal(values)
	return models.ContentBlock{Namespace: ns, Key: key, Value: b}
}

// seedContentBlocks loads the structural marketing content (the arrays that
// used to live in the frontend's seed-data.ts). Per-component UI strings
// are added namespace by namespace as the frontend is wired to next-intl.
// Upserts on every boot so the seed stays the source of truth in dev.
//
// Russian (ru) and Latvian (lv) are the two locales added alongside English
// here (P7 of docs/i18n-jsonb-content-design.md). One deliberate exception:
// destinations.cities[].city stays in English in every locale, because
// CityLink/DestinationsPage use that exact string both as the display
// label and as the `?where=` filter value matched against tour.title /
// tour.country - and tour content itself is synced live from Viator in
// English only (see seed_viator_tours.go), so translating just the city
// label would silently break the filter for ru/lv visitors.
func seedContentBlocks(db *gorm.DB) error {
	blocks := []models.ContentBlock{
		cb("seo", "siteTitle", map[string]any{
			"en": "Farhaven: small-group trips and tailor-made itineraries",
			"ru": "Farhaven: групповые туры и туры на заказ",
			"lv": "Farhaven: nelielu grupu ceļojumi un pielāgoti maršruti",
		}),
		cb("seo", "siteDescription", map[string]any{
			"en": "Small-group trips and tailor-made itineraries, planned by travelers who've been there.",
			"ru": "Групповые туры и туры на заказ, спланированные путешественниками, которые сами там побывали.",
			"lv": "Nelielu grupu ceļojumi un pielāgoti maršruti, ko izstrādājuši ceļotāji, kuri paši tur bijuši.",
		}),
		// Per-route <title> + meta description. Dynamic routes (tour, journal
		// post) build these from their own content instead.
		cb("seo", "home", map[string]any{
			"en": map[string]string{
				"title":       "Farhaven: small-group trips and tailor-made itineraries",
				"description": "Small-group trips and tailor-made itineraries, planned by travelers who've been there. Browse tours, destinations, and trip notes from the road.",
			},
			"ru": map[string]string{
				"title":       "Farhaven: групповые туры и туры на заказ",
				"description": "Групповые туры и туры на заказ, спланированные путешественниками, которые сами там побывали. Смотрите туры, направления и заметки о путешествиях.",
			},
			"lv": map[string]string{
				"title":       "Farhaven: nelielu grupu ceļojumi un pielāgoti maršruti",
				"description": "Nelielu grupu ceļojumi un pielāgoti maršruti, ko izstrādājuši ceļotāji, kuri paši tur bijuši. Pārlūkojiet tūres, galamērķus un ceļojumu piezīmes.",
			},
		}),
		cb("seo", "destinations", map[string]any{
			"en": map[string]string{
				"title":       "Tours & destinations",
				"description": "Browse every Farhaven small-group trip by destination, from beach escapes to mountain treks and city breaks across six continents.",
			},
			"ru": map[string]string{
				"title":       "Туры и направления",
				"description": "Просматривайте все групповые туры Farhaven по направлениям, от пляжного отдыха до горных походов и городских поездок на шести континентах.",
			},
			"lv": map[string]string{
				"title":       "Tūres un galamērķi",
				"description": "Pārlūkojiet visus Farhaven nelielu grupu ceļojumus pēc galamērķa, no pludmales atpūtas līdz kalnu pārgājieniem un pilsētu ceļojumiem sešos kontinentos.",
			},
		}),
		cb("seo", "journal", map[string]any{
			"en": map[string]string{
				"title":       "Journal",
				"description": "Travel stories, destination guides, and trip notes from the Farhaven team, written from the road.",
			},
			"ru": map[string]string{
				"title":       "Журнал",
				"description": "Путевые истории, гиды по направлениям и заметки о поездках от команды Farhaven, написанные прямо в дороге.",
			},
			"lv": map[string]string{
				"title":       "Žurnāls",
				"description": "Ceļojumu stāsti, galamērķu ceļveži un ceļojumu piezīmes no Farhaven komandas, rakstītas ceļā.",
			},
		}),
		cb("seo", "about", map[string]any{
			"en": map[string]string{
				"title":       "About Farhaven",
				"description": "Farhaven has designed small-group and tailor-made trips since 2014, run with local guides on routes we've walked ourselves.",
			},
			"ru": map[string]string{
				"title":       "О Farhaven",
				"description": "Farhaven разрабатывает групповые туры и туры на заказ с 2014 года, проводимые местными гидами по маршрутам, которые мы прошли сами.",
			},
			"lv": map[string]string{
				"title":       "Par Farhaven",
				"description": "Farhaven kopš 2014. gada izstrādā nelielu grupu un pielāgotus ceļojumus, ko vada vietējie gidi pa maršrutiem, kurus paši esam izstaigājuši.",
			},
		}),
		cb("seo", "contact", map[string]any{
			"en": map[string]string{
				"title":       "Contact",
				"description": "Questions about a trip or a booking? Reach the Farhaven team by phone, email, or the contact form. We reply within one business day.",
			},
			"ru": map[string]string{
				"title":       "Контакты",
				"description": "Вопросы о поездке или бронировании? Свяжитесь с командой Farhaven по телефону, электронной почте или через контактную форму. Мы отвечаем в течение одного рабочего дня.",
			},
			"lv": map[string]string{
				"title":       "Kontakti",
				"description": "Jautājumi par ceļojumu vai rezervāciju? Sazinieties ar Farhaven komandu pa tālruni, e-pastu vai kontaktformu. Atbildam viena darba dienas laikā.",
			},
		}),
		cb("seo", "help", map[string]any{
			"en": map[string]string{
				"title":       "Help center",
				"description": "Answers to common questions about booking, changing dates, what's included, group discounts, and reaching your guide.",
			},
			"ru": map[string]string{
				"title":       "Центр помощи",
				"description": "Ответы на частые вопросы о бронировании, изменении дат, включённых услугах, групповых скидках и связи с вашим гидом.",
			},
			"lv": map[string]string{
				"title":       "Palīdzības centrs",
				"description": "Atbildes uz biežākajiem jautājumiem par rezervēšanu, datumu maiņu, iekļautajiem pakalpojumiem, grupu atlaidēm un sazināšanos ar gidu.",
			},
		}),
		cb("seo", "cancellations", map[string]any{
			"en": map[string]string{
				"title":       "Cancellation options",
				"description": "How Farhaven refunds work: full refund 30+ days before departure, 50% at 15-29 days, plus free one-time rescheduling.",
			},
			"ru": map[string]string{
				"title":       "Условия отмены",
				"description": "Как работают возвраты Farhaven: полный возврат за 30+ дней до отправления, 50% за 15–29 дней, а также бесплатный перенос даты один раз.",
			},
			"lv": map[string]string{
				"title":       "Atcelšanas nosacījumi",
				"description": "Kā darbojas Farhaven atmaksas: pilna atmaksa 30+ dienas pirms izbraukšanas, 50% - 15-29 dienas, kā arī bezmaksas vienreizēja datuma maiņa.",
			},
		}),
		cb("seo", "trust", map[string]any{
			"en": map[string]string{
				"title":       "Trust & safety",
				"description": "Vetted local guides, PCI-compliant payments, 24/7 traveler support, and reviews only from travelers who completed a trip.",
			},
			"ru": map[string]string{
				"title":       "Доверие и безопасность",
				"description": "Проверенные местные гиды, платежи по стандарту PCI, круглосуточная поддержка путешественников и отзывы только от тех, кто завершил поездку.",
			},
			"lv": map[string]string{
				"title":       "Uzticamība un drošība",
				"description": "Pārbaudīti vietējie gidi, PCI standartam atbilstoši maksājumi, ceļotāju atbalsts 24/7 un atsauksmes tikai no ceļotājiem, kuri pabeiguši ceļojumu.",
			},
		}),
		cb("seo", "accessibility", map[string]any{
			"en": map[string]string{
				"title":       "Accessibility",
				"description": "Farhaven works toward WCAG 2.1 AA: keyboard navigation, sufficient contrast, and screen-reader-friendly markup. Tell us where we fall short.",
			},
			"ru": map[string]string{
				"title":       "Доступность",
				"description": "Farhaven стремится соответствовать стандарту WCAG 2.1 AA: навигация с клавиатуры, достаточная контрастность и разметка, удобная для программ чтения с экрана. Сообщите нам, если мы что-то упускаем.",
			},
			"lv": map[string]string{
				"title":       "Piekļūstamība",
				"description": "Farhaven strādā pie atbilstības WCAG 2.1 AA standartam: navigācija ar tastatūru, pietiekams kontrasts un ekrāna lasītājiem draudzīgs marķējums. Informējiet mūs, kur mums neizdodas.",
			},
		}),
		cb("seo", "sitemap", map[string]any{
			"en": map[string]string{
				"title":       "Sitemap",
				"description": "Every page on Farhaven in one place: tours, destinations, journal, help, and account pages.",
			},
			"ru": map[string]string{
				"title":       "Карта сайта",
				"description": "Все страницы Farhaven в одном месте: туры, направления, журнал, помощь и страницы аккаунта.",
			},
			"lv": map[string]string{
				"title":       "Vietnes karte",
				"description": "Visas Farhaven lapas vienuviet: tūres, galamērķi, žurnāls, palīdzība un konta lapas.",
			},
		}),
		cb("seo", "privacy", map[string]any{
			"en": map[string]string{
				"title":       "Privacy policy",
				"description": "What Farhaven collects, how we use it, who we share booking details with, and how to access or delete your data.",
			},
			"ru": map[string]string{
				"title":       "Политика конфиденциальности",
				"description": "Какие данные собирает Farhaven, как мы их используем, с кем делимся деталями бронирования и как получить доступ к своим данным или удалить их.",
			},
			"lv": map[string]string{
				"title":       "Privātuma politika",
				"description": "Ko Farhaven apkopo, kā mēs to izmantojam, ar ko dalāmies ar rezervācijas informāciju un kā piekļūt saviem datiem vai tos dzēst.",
			},
		}),
		cb("seo", "terms", map[string]any{
			"en": map[string]string{
				"title":       "Terms of service",
				"description": "The terms that apply to booking a trip with Farhaven: bookings, payments, cancellations, traveler conduct, and liability.",
			},
			"ru": map[string]string{
				"title":       "Условия использования",
				"description": "Условия, применяемые при бронировании поездки с Farhaven: бронирования, платежи, отмены, поведение путешественников и ответственность.",
			},
			"lv": map[string]string{
				"title":       "Pakalpojumu noteikumi",
				"description": "Noteikumi, kas attiecas uz ceļojuma rezervēšanu ar Farhaven: rezervācijas, maksājumi, atcelšana, ceļotāju uzvedība un atbildība.",
			},
		}),
		cb("seo", "login", map[string]any{
			"en": map[string]string{
				"title":       "Log in",
				"description": "Log in to your Farhaven account to see your itineraries, saved trips, and booking confirmations.",
			},
			"ru": map[string]string{
				"title":       "Вход",
				"description": "Войдите в свой аккаунт Farhaven, чтобы увидеть маршруты, сохранённые поездки и подтверждения бронирований.",
			},
			"lv": map[string]string{
				"title":       "Pieteikties",
				"description": "Piesakieties savā Farhaven kontā, lai redzētu maršrutus, saglabātos ceļojumus un rezervāciju apstiprinājumus.",
			},
		}),
		cb("seo", "register", map[string]any{
			"en": map[string]string{
				"title":       "Create your account",
				"description": "Create a free Farhaven account to save trips and keep every itinerary and confirmation in one place.",
			},
			"ru": map[string]string{
				"title":       "Создайте аккаунт",
				"description": "Создайте бесплатный аккаунт Farhaven, чтобы сохранять поездки и хранить все маршруты и подтверждения в одном месте.",
			},
			"lv": map[string]string{
				"title":       "Izveidojiet savu kontu",
				"description": "Izveidojiet bezmaksas Farhaven kontu, lai saglabātu ceļojumus un glabātu visus maršrutus un apstiprinājumus vienuviet.",
			},
		}),
		cb("seo", "profile", map[string]any{
			"en": map[string]string{
				"title":       "Your profile",
				"description": "Manage your Farhaven account, saved trips, and trip history.",
			},
			"ru": map[string]string{
				"title":       "Ваш профиль",
				"description": "Управляйте своим аккаунтом Farhaven, сохранёнными поездками и историей поездок.",
			},
			"lv": map[string]string{
				"title":       "Jūsu profils",
				"description": "Pārvaldiet savu Farhaven kontu, saglabātos ceļojumus un ceļojumu vēsturi.",
			},
		}),

		cb("nav", "home", map[string]any{"en": "Home", "ru": "Главная", "lv": "Sākums"}),
		cb("nav", "destinations", map[string]any{"en": "Destinations", "ru": "Направления", "lv": "Galamērķi"}),
		cb("nav", "journal", map[string]any{"en": "Journal", "ru": "Журнал", "lv": "Žurnāls"}),
		cb("nav", "about", map[string]any{"en": "About", "ru": "О нас", "lv": "Par mums"}),
		cb("nav", "contact", map[string]any{"en": "Contact", "ru": "Контакты", "lv": "Kontakti"}),
		cb("nav", "logIn", map[string]any{"en": "Log in", "ru": "Войти", "lv": "Pieteikties"}),
		cb("nav", "register", map[string]any{"en": "Register", "ru": "Регистрация", "lv": "Reģistrēties"}),
		cb("nav", "signOut", map[string]any{"en": "Sign out", "ru": "Выйти", "lv": "Izrakstīties"}),
		cb("nav", "profile", map[string]any{"en": "Profile", "ru": "Профиль", "lv": "Profils"}),
		cb("nav", "backToSearch", map[string]any{"en": "Back to search", "ru": "Назад к поиску", "lv": "Atpakaļ pie meklēšanas"}),
		cb("nav", "toggleMenu", map[string]any{"en": "Toggle menu", "ru": "Открыть или закрыть меню", "lv": "Pārslēgt izvēlni"}),
		cb("nav", "openMenu", map[string]any{"en": "Open menu", "ru": "Открыть меню", "lv": "Atvērt izvēlni"}),
		cb("nav", "toggleTheme", map[string]any{"en": "Toggle theme", "ru": "Переключить тему", "lv": "Pārslēgt tēmu"}),
		cb("nav", "language", map[string]any{"en": "Language", "ru": "Язык", "lv": "Valoda"}),

		cb("footer", "tagline", map[string]any{
			"en": "Small-group trips and tailor-made itineraries, planned by travelers who've been there.",
			"ru": "Групповые туры и туры на заказ, спланированные путешественниками, которые сами там побывали.",
			"lv": "Nelielu grupu ceļojumi un pielāgoti maršruti, ko izstrādājuši ceļotāji, kuri paši tur bijuši.",
		}),
		cb("footer", "backToTop", map[string]any{"en": "Back to top", "ru": "Наверх", "lv": "Uz augšu"}),
		cb("footer", "copyright", map[string]any{"en": "© 2026 Farhaven Travel Co.", "ru": "© 2026 Farhaven Travel Co.", "lv": "© 2026 Farhaven Travel Co."}),
		cb("footer", "legal", map[string]any{
			"en": []map[string]string{{"label": "Privacy", "href": "/privacy"}, {"label": "Terms", "href": "/terms"}, {"label": "Cookies", "href": "/cookies"}, {"label": "Sitemap", "href": "/sitemap"}},
			"ru": []map[string]string{{"label": "Конфиденциальность", "href": "/privacy"}, {"label": "Условия", "href": "/terms"}, {"label": "Cookie", "href": "/cookies"}, {"label": "Карта сайта", "href": "/sitemap"}},
			"lv": []map[string]string{{"label": "Privātums", "href": "/privacy"}, {"label": "Noteikumi", "href": "/terms"}, {"label": "Sīkfaili", "href": "/cookies"}, {"label": "Vietnes karte", "href": "/sitemap"}},
		}),
		cb("footer", "newsletterTitle", map[string]any{
			"en": "Get trip ideas in your inbox",
			"ru": "Получайте идеи для поездок на почту",
			"lv": "Saņemiet ceļojumu idejas savā e-pastā",
		}),
		cb("footer", "newsletterSubtitle", map[string]any{
			"en": "New itineraries and last-minute spots, a couple of times a month.",
			"ru": "Новые маршруты и горящие предложения, пару раз в месяц.",
			"lv": "Jauni maršruti un pēdējā brīža piedāvājumi dažas reizes mēnesī.",
		}),
		cb("footer", "newsletterPlaceholder", map[string]any{"en": "you@example.com", "ru": "you@example.com", "lv": "you@example.com"}),
		cb("footer", "newsletterButton", map[string]any{"en": "Subscribe", "ru": "Подписаться", "lv": "Abonēt"}),
		cb("footer", "newsletterSending", map[string]any{"en": "Subscribing…", "ru": "Оформляем подписку…", "lv": "Abonē…"}),
		cb("footer", "newsletterDone", map[string]any{"en": "You're subscribed. Welcome aboard.", "ru": "Вы подписаны. Добро пожаловать!", "lv": "Jūs esat abonējis. Laipni lūdzam!"}),
		cb("footer", "newsletterError", map[string]any{"en": "Something went wrong. Try again.", "ru": "Что-то пошло не так. Попробуйте снова.", "lv": "Kaut kas nogāja greizi. Mēģiniet vēlreiz."}),
		cb("footer", "newsletterHoneypotLabel", map[string]any{"en": "Leave this field empty", "ru": "Оставьте это поле пустым", "lv": "Atstājiet šo lauku tukšu"}),

		cb("home", "heroTitle", map[string]any{"en": "Inspiration for future getaways", "ru": "Вдохновение для будущих поездок", "lv": "Iedvesma turpmākiem ceļojumiem"}),
		cb("home", "heroSubtitle", map[string]any{
			"en": "Small-group trips and tailor-made itineraries, planned by travelers who've been there.",
			"ru": "Групповые туры и туры на заказ, спланированные путешественниками, которые сами там побывали.",
			"lv": "Nelielu grupu ceļojumi un pielāgoti maršruti, ko izstrādājuši ceļotāji, kuri paši tur bijuši.",
		}),
		cb("home", "popularTours", map[string]any{"en": "Popular tours", "ru": "Популярные туры", "lv": "Populārākās tūres"}),
		cb("home", "newExperiences", map[string]any{"en": "New experiences", "ru": "Новые впечатления", "lv": "Jaunākā pieredze"}),
		cb("home", "newBadge", map[string]any{"en": "New", "ru": "Новинка", "lv": "Jauns"}),
		cb("home", "popularDestinations", map[string]any{"en": "Popular destinations", "ru": "Популярные направления", "lv": "Populāri galamērķi"}),
		cb("home", "fromTheJournal", map[string]any{"en": "From the journal", "ru": "Из журнала", "lv": "No žurnāla"}),
		cb("home", "seeAll", map[string]any{"en": "See all", "ru": "Смотреть все", "lv": "Skatīt visu"}),
		cb("home", "weekendTrips", map[string]any{"en": "Weekend trips", "ru": "Поездки на выходные", "lv": "Nedēļas nogales ceļojumi"}),
		cb("home", "shortTripsTitle", map[string]any{"en": "Short trips near you", "ru": "Короткие поездки рядом с вами", "lv": "Īsi ceļojumi jūsu tuvumā"}),
		cb("home", "shortTripsSubtitle", map[string]any{
			"en": "Weekend-length getaways you can book on short notice. See what's close by.",
			"ru": "Поездки длиной в выходные, которые можно забронировать без долгого ожидания. Смотрите, что рядом.",
			"lv": "Nedēļas nogales garumā ceļojumi, ko var rezervēt īsā laikā. Uzziniet, kas ir tuvumā.",
		}),
		cb("home", "whyTitle", map[string]any{"en": "Why travel with us", "ru": "Почему стоит путешествовать с нами", "lv": "Kāpēc ceļot ar mums"}),
		cb("home", "whyPoints", map[string]any{
			"en": []map[string]string{
				{"title": "Small groups", "text": "Capped at ten travellers, always."},
				{"title": "Local guides", "text": "People who live where you're going."},
				{"title": "Routes we've walked", "text": "Every itinerary tested by our own team."},
				{"title": "No hidden detours", "text": "No packed buses, no commission-driven stops."},
			},
			"ru": []map[string]string{
				{"title": "Небольшие группы", "text": "Всегда не более десяти путешественников."},
				{"title": "Местные гиды", "text": "Люди, которые живут там, куда вы едете."},
				{"title": "Проверенные маршруты", "text": "Каждый маршрут протестирован нашей командой."},
				{"title": "Без скрытых остановок", "text": "Никаких переполненных автобусов и остановок ради комиссии."},
			},
			"lv": []map[string]string{
				{"title": "Nelielas grupas", "text": "Vienmēr ne vairāk kā desmit ceļotāji."},
				{"title": "Vietējie gidi", "text": "Cilvēki, kas dzīvo tur, kurp dodaties."},
				{"title": "Maršruti, ko esam izstaigājuši", "text": "Katru maršrutu pārbaudījusi mūsu komanda."},
				{"title": "Bez slēptiem apkārtceļiem", "text": "Bez pārpildītiem autobusiem un apstāšanās komisijas dēļ."},
			},
		}),
		cb("home", "ctaTitle", map[string]any{"en": "Your next trip is one click away", "ru": "Ваша следующая поездка - в одном клике", "lv": "Jūsu nākamais ceļojums ir viena klikšķa attālumā"}),
		cb("home", "ctaSubtitle", map[string]any{"en": "Browse the full catalogue and find the trip that fits.", "ru": "Просмотрите весь каталог и найдите подходящую поездку.", "lv": "Pārlūkojiet visu katalogu un atrodiet piemērotu ceļojumu."}),
		cb("home", "ctaButton", map[string]any{"en": "Find your tour", "ru": "Найти тур", "lv": "Atrast tūri"}),
		cb("home", "mapPrompt", map[string]any{"en": "Allow location access to see trips near you", "ru": "Разрешите доступ к геолокации, чтобы увидеть поездки рядом с вами", "lv": "Atļaujiet piekļuvi atrašanās vietai, lai redzētu ceļojumus jūsu tuvumā"}),
		cb("home", "mapEnable", map[string]any{"en": "Enable location", "ru": "Включить геолокацию", "lv": "Iespējot atrašanās vietu"}),
		cb("home", "mapUnavailable", map[string]any{"en": "Location unavailable, showing Lisbon", "ru": "Геолокация недоступна, показан Лиссабон", "lv": "Atrašanās vieta nav pieejama, rāda Lisabonu"}),
		cb("home", "trustTitle", map[string]any{"en": "Farhaven by the numbers", "ru": "Farhaven в цифрах", "lv": "Farhaven skaitļos"}),
		cb("home", "trustStats", map[string]any{
			"en": []map[string]string{
				{"value": "12,000+", "label": "Travelers hosted"},
				{"value": "170+", "label": "Tours available"},
				{"value": "46", "label": "Countries covered"},
				{"value": "10", "label": "Avg. group size"},
			},
			"ru": []map[string]string{
				{"value": "12 000+", "label": "Принятых путешественников"},
				{"value": "170+", "label": "Доступных туров"},
				{"value": "46", "label": "Охваченных стран"},
				{"value": "10", "label": "Средний размер группы"},
			},
			"lv": []map[string]string{
				{"value": "12 000+", "label": "Uzņemti ceļotāji"},
				{"value": "170+", "label": "Pieejamas tūres"},
				{"value": "46", "label": "Aptvertas valstis"},
				{"value": "10", "label": "Vidējais grupas lielums"},
			},
		}),
		cb("home", "testimonialsTitle", map[string]any{"en": "What travelers say", "ru": "Что говорят путешественники", "lv": "Ko saka ceļotāji"}),
		cb("home", "testimonials", map[string]any{
			"en": []map[string]string{
				{"quote": "Our guide knew every hidden trattoria in the city - nothing about this felt like a tour bus itinerary.", "author": "Maren K.", "trip": "Tuscany Food & Wine Week", "rating": "5"},
				{"quote": "Ten people, one van, and guides who'd clearly done this a hundred times. Best trip we've taken as a family.", "author": "Diego R.", "trip": "Patagonia Trekking Circuit", "rating": "5"},
				{"quote": "I've done group tours before and hated the pace. This was the first one that felt unhurried.", "author": "Priya S.", "trip": "Kyoto & the Inland Sea", "rating": "4"},
				{"quote": "No sales pitches, no gem shops, no forced souvenir stops. Just the places we actually wanted to see.", "author": "Tomasz W.", "trip": "Moroccan Desert Traverse", "rating": "5"},
				{"quote": "Booked six weeks out and the itinerary was still adjusted for a closure we didn't even know about.", "author": "Fiona L.", "trip": "Icelandic Ring Road", "rating": "5"},
				{"quote": "Small group meant we actually got to know the other travelers. Already planning our next one.", "author": "Aiden M.", "trip": "Vietnam Coast to Highlands", "rating": "4"},
			},
			"ru": []map[string]string{
				{"quote": "Наш гид знал каждую скрытую тратторию в городе, ничего похожего на автобусный тур.", "author": "Maren K.", "trip": "Неделя еды и вина в Тоскане", "rating": "5"},
				{"quote": "Десять человек, один микроавтобус и гиды, которые явно делали это уже сотню раз. Лучшая поездка нашей семьи.", "author": "Diego R.", "trip": "Треккинговый маршрут по Патагонии", "rating": "5"},
				{"quote": "Я и раньше бывал в групповых турах и терпеть не мог темп. Это первый тур, где не было спешки.", "author": "Priya S.", "trip": "Киото и Внутреннее Японское море", "rating": "4"},
				{"quote": "Никаких навязчивых продаж, ювелирных магазинов и обязательных остановок за сувенирами. Только те места, которые мы действительно хотели увидеть.", "author": "Tomasz W.", "trip": "Переход через марокканскую пустыню", "rating": "5"},
				{"quote": "Забронировали за шесть недель, а маршрут всё равно скорректировали из-за закрытия, о котором мы даже не знали.", "author": "Fiona L.", "trip": "Кольцевая дорога Исландии", "rating": "5"},
				{"quote": "Небольшая группа позволила нам по-настоящему познакомиться с другими путешественниками. Уже планируем следующую поездку.", "author": "Aiden M.", "trip": "Вьетнам: от побережья до нагорья", "rating": "4"},
			},
			"lv": []map[string]string{
				{"quote": "Mūsu gids zināja katru slēpto trattoria pilsētā, nekas neatgādināja autobusa ekskursiju.", "author": "Maren K.", "trip": "Toskānas ēdiena un vīna nedēļa", "rating": "5"},
				{"quote": "Desmit cilvēki, viens mikroautobuss un gidi, kas acīmredzot to darījuši simtiem reižu. Labākais ceļojums, ko mūsu ģimene jebkad piedzīvojusi.", "author": "Diego R.", "trip": "Patagonijas pārgājienu maršruts", "rating": "5"},
				{"quote": "Iepriekš esmu bijis grupu tūrēs un ienīdu tempu. Šī bija pirmā, kur nekur nesteidzās.", "author": "Priya S.", "trip": "Kioto un Japānas Iekšējā jūra", "rating": "4"},
				{"quote": "Bez pārdošanas runām, dārgakmeņu veikaliem un piespiedu suvenīru pieturām. Tikai tās vietas, ko patiešām gribējām redzēt.", "author": "Tomasz W.", "trip": "Marokas tuksneša šķērsojums", "rating": "5"},
				{"quote": "Rezervējām sešas nedēļas iepriekš, un maršruts tik un tā tika pielāgots slēgšanai, par kuru mēs pat nezinājām.", "author": "Fiona L.", "trip": "Islandes gredzenceļš", "rating": "5"},
				{"quote": "Neliela grupa deva iespēju patiešām iepazīt pārējos ceļotājus. Jau plānojam nākamo ceļojumu.", "author": "Aiden M.", "trip": "Vjetnama: no krasta līdz kalnu apgabaliem", "rating": "4"},
			},
		}),

		cb("search", "where", map[string]any{"en": "Where", "ru": "Куда", "lv": "Kur"}),
		cb("search", "when", map[string]any{"en": "When", "ru": "Когда", "lv": "Kad"}),
		cb("search", "who", map[string]any{"en": "Who", "ru": "Кто", "lv": "Kas"}),
		cb("search", "anywhere", map[string]any{"en": "Anywhere", "ru": "Куда угодно", "lv": "Jebkur"}),
		cb("search", "addDates", map[string]any{"en": "Add dates", "ru": "Добавить даты", "lv": "Pievienot datumus"}),
		cb("search", "addGuests", map[string]any{"en": "Add guests", "ru": "Добавить гостей", "lv": "Pievienot viesus"}),
		cb("search", "search", map[string]any{"en": "Search", "ru": "Поиск", "lv": "Meklēt"}),
		cb("search", "close", map[string]any{"en": "Close search", "ru": "Закрыть поиск", "lv": "Aizvērt meklēšanu"}),
		cb("search", "searchDestinations", map[string]any{"en": "Search destinations", "ru": "Поиск направлений", "lv": "Meklēt galamērķus"}),
		cb("search", "suggestedDestinations", map[string]any{"en": "Suggested destinations", "ru": "Рекомендуемые направления", "lv": "Ieteiktie galamērķi"}),
		cb("search", "noMatches", map[string]any{"en": "No matches", "ru": "Совпадений не найдено", "lv": "Nav atbilstību"}),
		cb("search", "tabDates", map[string]any{"en": "Dates", "ru": "Даты", "lv": "Datumi"}),
		cb("search", "tabFlexible", map[string]any{"en": "Flexible", "ru": "Гибкие даты", "lv": "Elastīgi"}),
		cb("search", "prevMonth", map[string]any{"en": "Previous month", "ru": "Предыдущий месяц", "lv": "Iepriekšējais mēnesis"}),
		cb("search", "nextMonth", map[string]any{"en": "Next month", "ru": "Следующий месяц", "lv": "Nākamais mēnesis"}),
		cb("search", "weekdays", map[string]any{
			"en": []string{"Mo", "Tu", "We", "Th", "Fr", "Sa", "Su"},
			"ru": []string{"Пн", "Вт", "Ср", "Чт", "Пт", "Сб", "Вс"},
			"lv": []string{"Pr", "Ot", "Tr", "Ce", "Pk", "Se", "Sv"},
		}),
		cb("search", "flexWeekend", map[string]any{"en": "A weekend", "ru": "Выходные", "lv": "Nedēļas nogale"}),
		cb("search", "flexWeek", map[string]any{"en": "A week", "ru": "Неделя", "lv": "Nedēļa"}),
		cb("search", "flexMonth", map[string]any{"en": "A month", "ru": "Месяц", "lv": "Mēnesis"}),
		cb("search", "adults", map[string]any{"en": "Adults", "ru": "Взрослые", "lv": "Pieaugušie"}),
		cb("search", "adultsSub", map[string]any{"en": "Ages 13 or above", "ru": "От 13 лет", "lv": "No 13 gadu vecuma"}),
		cb("search", "children", map[string]any{"en": "Children", "ru": "Дети", "lv": "Bērni"}),
		cb("search", "childrenSub", map[string]any{"en": "Ages 2 – 12", "ru": "От 2 до 12 лет", "lv": "No 2 līdz 12 gadiem"}),
		cb("search", "infants", map[string]any{"en": "Infants", "ru": "Младенцы", "lv": "Zīdaiņi"}),
		cb("search", "infantsSub", map[string]any{"en": "Under 2", "ru": "До 2 лет", "lv": "Līdz 2 gadiem"}),
		cb("search", "pets", map[string]any{"en": "Pets", "ru": "Питомцы", "lv": "Mājdzīvnieki"}),
		cb("search", "petsSub", map[string]any{"en": "Travelling with an animal", "ru": "Путешествие с животным", "lv": "Ceļojums ar dzīvnieku"}),
		cb("search", "guestsCount", map[string]any{
			"en": "{count, plural, one {# guest} other {# guests}}",
			"ru": "{count, plural, one {# гость} few {# гостя} many {# гостей} other {# гостей}}",
			"lv": "{count, plural, zero {# viesu} one {# viesis} other {# viesi}}",
		}),
		cb("search", "infantsCount", map[string]any{
			"en": "{count, plural, one {# infant} other {# infants}}",
			"ru": "{count, plural, one {# младенец} few {# младенца} many {# младенцев} other {# младенцев}}",
			"lv": "{count, plural, zero {# zīdaiņu} one {# zīdainis} other {# zīdaiņi}}",
		}),
		cb("search", "petsCount", map[string]any{
			"en": "{count, plural, one {# pet} other {# pets}}",
			"ru": "{count, plural, one {# питомец} few {# питомца} many {# питомцев} other {# питомцев}}",
			"lv": "{count, plural, zero {# mājdzīvnieku} one {# mājdzīvnieks} other {# mājdzīvnieki}}",
		}),
		cb("search", "increase", map[string]any{"en": "Increase {label}", "ru": "Увеличить: {label}", "lv": "Palielināt: {label}"}),
		cb("search", "decrease", map[string]any{"en": "Decrease {label}", "ru": "Уменьшить: {label}", "lv": "Samazināt: {label}"}),

		cb("tour", "guestFavorite", map[string]any{"en": "Guest favorite", "ru": "Выбор гостей", "lv": "Viesu favorīts"}),
		cb("tour", "backToDestinations", map[string]any{"en": "Back to destinations", "ru": "Назад к направлениям", "lv": "Atpakaļ pie galamērķiem"}),
		cb("tour", "startDateLabel", map[string]any{"en": "Start date", "ru": "Дата начала", "lv": "Sākuma datums"}),
		cb("tour", "travelersLabel", map[string]any{"en": "Travelers", "ru": "Путешественники", "lv": "Ceļotāji"}),
		cb("tour", "bookingConfirmedTitle", map[string]any{"en": "Reservation received", "ru": "Бронирование получено", "lv": "Rezervācija saņemta"}),
		cb("tour", "bookingConfirmedBody", map[string]any{
			"en": "{travelers, plural, one {# traveler} other {# travelers}} · {date}. We'll be in touch to confirm.",
			"ru": "{travelers, plural, one {# путешественник} few {# путешественника} many {# путешественников} other {# путешественников}} · {date}. Мы свяжемся с вами для подтверждения.",
			"lv": "{travelers, plural, zero {# ceļotāju} one {# ceļotājs} other {# ceļotāji}} · {date}. Sazināsimies, lai apstiprinātu.",
		}),
		cb("tour", "bookingConfirmedTotal", map[string]any{"en": "Total: {total}", "ru": "Итого: {total}", "lv": "Kopā: {total}"}),
		cb("tour", "bookingError", map[string]any{"en": "Could not save your reservation. Please try again.", "ru": "Не удалось сохранить бронирование. Попробуйте снова.", "lv": "Neizdevās saglabāt rezervāciju. Lūdzu, mēģiniet vēlreiz."}),
		cb("tour", "aboutArea", map[string]any{"en": "About {country}", "ru": "О стране {country}", "lv": "Par {country}"}),
		cb("tour", "readMoreWikipedia", map[string]any{"en": "Read more on Wikipedia", "ru": "Подробнее в Википедии", "lv": "Lasīt vairāk Vikipēdijā"}),
		cb("tour", "readReviewsOnViator", map[string]any{"en": "Read reviews on Viator", "ru": "Читать отзывы на Viator", "lv": "Lasīt atsauksmes Viator"}),
		cb("tour", "viewOnViator", map[string]any{"en": "View on Viator", "ru": "Смотреть на Viator", "lv": "Skatīt Viator"}),
		cb("tour", "downloadPdf", map[string]any{"en": "Download trip PDF", "ru": "Скачать PDF поездки", "lv": "Lejupielādēt ceļojuma PDF"}),
		cb("tour", "whereToStay", map[string]any{"en": "Where to stay", "ru": "Где остановиться", "lv": "Kur apmesties"}),
		cb("tour", "moreHotelsOnBooking", map[string]any{"en": "See more hotels on Booking.com", "ru": "Больше отелей на Booking.com", "lv": "Vairāk viesnīcu vietnē Booking.com"}),
		cb("tour", "showAllHotels", map[string]any{"en": "Show all {count} hotels", "ru": "Показать все отели ({count})", "lv": "Rādīt visas viesnīcas ({count})"}),
		cb("tour", "factDuration", map[string]any{"en": "Duration", "ru": "Длительность", "lv": "Ilgums"}),
		cb("tour", "factGroup", map[string]any{"en": "Group", "ru": "Группа", "lv": "Grupa"}),
		cb("tour", "factLanguages", map[string]any{"en": "Languages", "ru": "Языки", "lv": "Valodas"}),
		cb("tour", "factCancellation", map[string]any{"en": "Cancellation", "ru": "Отмена", "lv": "Atcelšana"}),
		cb("tour", "valLanguages", map[string]any{"en": "English", "ru": "Английский", "lv": "Angļu"}),
		cb("tour", "valCancellation", map[string]any{"en": "Free 48h", "ru": "Бесплатно за 48ч", "lv": "Bezmaksas 48h"}),
		cb("tour", "daysCount", map[string]any{
			"en": "{count, plural, one {# day} other {# days}}",
			"ru": "{count, plural, one {# день} few {# дня} many {# дней} other {# дней}}",
			"lv": "{count, plural, zero {# dienu} one {# diena} other {# dienas}}",
		}),
		cb("tour", "reviewsCount", map[string]any{
			"en": "{count, plural, one {# review} other {# reviews}}",
			"ru": "{count, plural, one {# отзыв} few {# отзыва} many {# отзывов} other {# отзывов}}",
			"lv": "{count, plural, zero {# atsauksmju} one {# atsauksme} other {# atsauksmes}}",
		}),
		cb("tour", "overview", map[string]any{"en": "Overview", "ru": "Обзор", "lv": "Pārskats"}),
		cb("tour", "included", map[string]any{"en": "What's included", "ru": "Что включено", "lv": "Kas iekļauts"}),
		cb("tour", "dayByDay", map[string]any{"en": "Day by day", "ru": "По дням", "lv": "Diena pa dienai"}),
		cb("tour", "gettingThere", map[string]any{"en": "Getting there", "ru": "Как добраться", "lv": "Kā nokļūt"}),
		cb("tour", "reviews", map[string]any{"en": "Reviews", "ru": "Отзывы", "lv": "Atsauksmes"}),
		cb("tour", "goodToKnow", map[string]any{"en": "Good to know", "ru": "Полезно знать", "lv": "Noderīgi zināt"}),
		cb("tour", "alsoLike", map[string]any{"en": "You might also like", "ru": "Вам может понравиться", "lv": "Jums varētu patikt arī"}),
		cb("tour", "showMoreReviews", map[string]any{"en": "Show {count} more reviews", "ru": "Показать ещё {count} отзывов", "lv": "Rādīt vēl {count} atsauksmes"}),
		cb("tour", "meetingPoint", map[string]any{"en": "Meeting point", "ru": "Место встречи", "lv": "Tikšanās vieta"}),
		cb("tour", "directions", map[string]any{"en": "Directions", "ru": "Маршрут", "lv": "Norādes"}),
		cb("tour", "gettingAround", map[string]any{"en": "Getting around", "ru": "Передвижение на месте", "lv": "Pārvietošanās uz vietas"}),
		cb("tour", "whatToBring", map[string]any{"en": "What to bring", "ru": "Что взять с собой", "lv": "Ko ņemt līdzi"}),
		cb("tour", "openInMaps", map[string]any{"en": "Open in Google Maps", "ru": "Открыть в Google Картах", "lv": "Atvērt Google Maps"}),
		cb("tour", "verifiedOnly", map[string]any{"en": "Verified travellers only", "ru": "Только проверенные путешественники", "lv": "Tikai pārbaudīti ceļotāji"}),
		cb("tour", "leaveReview", map[string]any{"en": "Leave a review", "ru": "Оставить отзыв", "lv": "Atstāt atsauksmi"}),
		cb("tour", "leaveReviewNote", map[string]any{"en": "You need an account to leave a review, and can post one per trip.", "ru": "Чтобы оставить отзыв, нужен аккаунт, на одну поездку можно оставить один отзыв.", "lv": "Lai atstātu atsauksmi, nepieciešams konts, un par katru ceļojumu var atstāt vienu atsauksmi."}),
		cb("tour", "perPerson", map[string]any{"en": "/ person", "ru": "/ чел.", "lv": "/ personai"}),
		cb("tour", "reserve", map[string]any{"en": "Reserve", "ru": "Забронировать", "lv": "Rezervēt"}),
		cb("tour", "notChargedYet", map[string]any{"en": "You won't be charged yet", "ru": "Оплата пока не будет списана", "lv": "Maksa vēl netiks iekasēta"}),
		cb("tour", "freeCancellation", map[string]any{"en": "Free cancellation up to 48h before", "ru": "Бесплатная отмена за 48 часов до начала", "lv": "Bezmaksas atcelšana līdz 48h pirms"}),
		cb("tour", "payLater", map[string]any{"en": "Reserve now, pay later", "ru": "Забронируйте сейчас, оплатите позже", "lv": "Rezervējiet tagad, maksājiet vēlāk"}),
		cb("tour", "questions", map[string]any{"en": "Questions?", "ru": "Вопросы?", "lv": "Jautājumi?"}),
		cb("tour", "contactUs", map[string]any{"en": "Contact us", "ru": "Свяжитесь с нами", "lv": "Sazinieties ar mums"}),
		cb("tour", "pickRating", map[string]any{"en": "Pick a star rating first.", "ru": "Сначала выберите оценку в звёздах.", "lv": "Vispirms izvēlieties vērtējumu zvaigznēs."}),
		cb("tour", "reviewTooShort", map[string]any{"en": "Add a few words about the trip.", "ru": "Добавьте несколько слов о поездке.", "lv": "Pievienojiet dažus vārdus par ceļojumu."}),
		cb("tour", "reviewSubmitted", map[string]any{"en": "Thanks, your review is now live.", "ru": "Спасибо, ваш отзыв опубликован.", "lv": "Paldies, jūsu atsauksme ir publicēta."}),
		cb("tour", "reviewError", map[string]any{"en": "Could not post your review. Please try again.", "ru": "Не удалось опубликовать отзыв. Попробуйте снова.", "lv": "Neizdevās publicēt atsauksmi. Lūdzu, mēģiniet vēlreiz."}),
		cb("tour", "reviewSignedOut", map[string]any{"en": "Sign in to leave a review.", "ru": "Войдите, чтобы оставить отзыв.", "lv": "Piesakieties, lai atstātu atsauksmi."}),
		cb("tour", "signIn", map[string]any{"en": "Sign in", "ru": "Войти", "lv": "Pieteikties"}),

		cb("journal", "kicker", map[string]any{"en": "Stories · guides · trip notes", "ru": "Истории · гиды · заметки о поездках", "lv": "Stāsti · ceļveži · ceļojumu piezīmes"}),
		cb("journal", "heading", map[string]any{"en": "Journal", "ru": "Журнал", "lv": "Žurnāls"}),
		cb("journal", "backToJournal", map[string]any{"en": "Back to journal", "ru": "Назад в журнал", "lv": "Atpakaļ uz žurnālu"}),
		cb("journal", "readNext", map[string]any{"en": "Read next", "ru": "Читайте далее", "lv": "Lasiet tālāk"}),

		cb("forms", "orDivider", map[string]any{"en": "or", "ru": "или", "lv": "vai"}),
		cb("forms", "backToHome", map[string]any{"en": "Back to home", "ru": "На главную", "lv": "Atpakaļ uz sākumu"}),
		cb("forms", "submitError", map[string]any{"en": "Something went wrong. Try again.", "ru": "Что-то пошло не так. Попробуйте снова.", "lv": "Kaut kas nogāja greizi. Mēģiniet vēlreiz."}),
		cb("forms", "emailLabel", map[string]any{"en": "Email", "ru": "Электронная почта", "lv": "E-pasts"}),
		cb("forms", "emailPlaceholder", map[string]any{"en": "jamie@example.com", "ru": "jamie@example.com", "lv": "jamie@example.com"}),
		cb("forms", "passwordLabel", map[string]any{"en": "Password", "ru": "Пароль", "lv": "Parole"}),
		cb("forms", "errEmail", map[string]any{"en": "Enter a valid email address", "ru": "Введите корректный адрес электронной почты", "lv": "Ievadiet derīgu e-pasta adresi"}),
		cb("forms", "errPasswordRequired", map[string]any{"en": "Enter your password", "ru": "Введите пароль", "lv": "Ievadiet paroli"}),
		cb("forms", "errNameRequired", map[string]any{"en": "Enter your full name", "ru": "Введите полное имя", "lv": "Ievadiet pilnu vārdu"}),
		cb("forms", "errNameLetters", map[string]any{"en": "Name can only contain letters", "ru": "Имя может содержать только буквы", "lv": "Vārdā drīkst būt tikai burti"}),
		cb("forms", "errNameLong", map[string]any{"en": "Name is too long", "ru": "Имя слишком длинное", "lv": "Vārds ir pārāk garš"}),
		cb("forms", "errPasswordShort", map[string]any{"en": "Use at least 8 characters", "ru": "Используйте не менее 8 символов", "lv": "Izmantojiet vismaz 8 rakstzīmes"}),
		cb("forms", "errPasswordLong", map[string]any{"en": "Password must be at most 72 characters", "ru": "Пароль должен содержать не более 72 символов", "lv": "Parolei jābūt ne garākai par 72 rakstzīmēm"}),
		cb("forms", "errMessageShort", map[string]any{"en": "Enter at least {min} characters", "ru": "Введите не менее {min} символов", "lv": "Ievadiet vismaz {min} rakstzīmes"}),
		cb("forms", "errMessageLong", map[string]any{"en": "Message is too long", "ru": "Сообщение слишком длинное", "lv": "Ziņojums ir pārāk garš"}),
		cb("forms", "errMessageLinks", map[string]any{"en": "Please remove links from your message", "ru": "Пожалуйста, уберите ссылки из сообщения", "lv": "Lūdzu, noņemiet saites no ziņojuma"}),
		cb("forms", "loginTitle", map[string]any{"en": "Log in", "ru": "Вход", "lv": "Pieteikšanās"}),
		cb("forms", "loginSubtitle", map[string]any{"en": "Welcome back to Farhaven.", "ru": "С возвращением в Farhaven.", "lv": "Laipni lūdzam atpakaļ Farhaven."}),
		cb("forms", "loggingIn", map[string]any{"en": "Logging in…", "ru": "Выполняется вход…", "lv": "Notiek pieteikšanās…"}),
		cb("forms", "loginDoneTitle", map[string]any{"en": "Welcome back", "ru": "С возвращением", "lv": "Laipni lūdzam atpakaļ"}),
		cb("forms", "loginDoneBody", map[string]any{"en": "You're logged in as {email}.", "ru": "Вы вошли как {email}.", "lv": "Jūs esat pieteicies kā {email}."}),
		cb("forms", "loginPasswordPlaceholder", map[string]any{"en": "Your password", "ru": "Ваш пароль", "lv": "Jūsu parole"}),
		cb("forms", "noAccount", map[string]any{"en": "New to Farhaven?", "ru": "Впервые на Farhaven?", "lv": "Pirmoreiz Farhaven?"}),
		cb("forms", "createAccountLink", map[string]any{"en": "Create an account", "ru": "Создать аккаунт", "lv": "Izveidot kontu"}),
		cb("forms", "registerTitle", map[string]any{"en": "Create your account", "ru": "Создайте аккаунт", "lv": "Izveidojiet savu kontu"}),
		cb("forms", "registerSubtitle", map[string]any{"en": "Free to join. Takes less than a minute.", "ru": "Бесплатно. Занимает меньше минуты.", "lv": "Bezmaksas. Aizņem mazāk nekā minūti."}),
		cb("forms", "creatingAccount", map[string]any{"en": "Creating account…", "ru": "Создание аккаунта…", "lv": "Izveido kontu…"}),
		cb("forms", "registerCta", map[string]any{"en": "Create account", "ru": "Создать аккаунт", "lv": "Izveidot kontu"}),
		cb("forms", "registerDoneTitle", map[string]any{"en": "You're all set", "ru": "Всё готово", "lv": "Viss ir gatavs"}),
		cb("forms", "registerDoneBody", map[string]any{"en": "Check {email} to confirm your email. We'll send trip details there.", "ru": "Проверьте {email}, чтобы подтвердить почту. Туда же придут детали поездок.", "lv": "Pārbaudiet {email}, lai apstiprinātu e-pastu. Tur nosūtīsim arī ceļojumu informāciju."}),
		cb("forms", "nameLabel", map[string]any{"en": "Full name", "ru": "Полное имя", "lv": "Pilns vārds"}),
		cb("forms", "namePlaceholder", map[string]any{"en": "Jamie Rivera", "ru": "Jamie Rivera", "lv": "Jamie Rivera"}),
		cb("forms", "registerPasswordPlaceholder", map[string]any{"en": "At least 8 characters", "ru": "Не менее 8 символов", "lv": "Vismaz 8 rakstzīmes"}),
		cb("forms", "emailNote", map[string]any{"en": "We'll only use your email to send trip confirmations.", "ru": "Мы используем вашу почту только для отправки подтверждений поездок.", "lv": "Mēs izmantosim jūsu e-pastu tikai ceļojumu apstiprinājumu nosūtīšanai."}),
		cb("forms", "haveAccount", map[string]any{"en": "Already have an account?", "ru": "Уже есть аккаунт?", "lv": "Jau ir konts?"}),
		cb("forms", "logInLink", map[string]any{"en": "Log in", "ru": "Войти", "lv": "Pieteikties"}),
		cb("forms", "bookingInterest", map[string]any{"en": "Booking interest:", "ru": "Интерес к бронированию:", "lv": "Interese par rezervāciju:"}),
		cb("forms", "change", map[string]any{"en": "Change", "ru": "Изменить", "lv": "Mainīt"}),
		cb("forms", "contactNameLabel", map[string]any{"en": "Name", "ru": "Имя", "lv": "Vārds"}),
		cb("forms", "contactNamePlaceholder", map[string]any{"en": "Your name", "ru": "Ваше имя", "lv": "Jūsu vārds"}),
		cb("forms", "errNameRequiredShort", map[string]any{"en": "Enter your name", "ru": "Введите имя", "lv": "Ievadiet vārdu"}),
		cb("forms", "contactEmailPlaceholder", map[string]any{"en": "you@example.com", "ru": "you@example.com", "lv": "you@example.com"}),
		cb("forms", "messageLabel", map[string]any{"en": "Message", "ru": "Сообщение", "lv": "Ziņojums"}),
		cb("forms", "messagePlaceholder", map[string]any{"en": "How can we help?", "ru": "Чем можем помочь?", "lv": "Kā mēs varam palīdzēt?"}),
		cb("forms", "sending", map[string]any{"en": "Sending…", "ru": "Отправка…", "lv": "Sūta…"}),
		cb("forms", "sendMessage", map[string]any{"en": "Send message", "ru": "Отправить сообщение", "lv": "Sūtīt ziņojumu"}),
		cb("forms", "contactDoneTitle", map[string]any{"en": "Message sent", "ru": "Сообщение отправлено", "lv": "Ziņojums nosūtīts"}),
		cb("forms", "contactDoneBody", map[string]any{"en": "We reply within one business day.", "ru": "Мы отвечаем в течение одного рабочего дня.", "lv": "Atbildam viena darba dienas laikā."}),
		cb("forms", "honeypotLabel", map[string]any{"en": "Leave this field empty", "ru": "Оставьте это поле пустым", "lv": "Atstājiet šo lauku tukšu"}),
		cb("forms", "continueWithGoogle", map[string]any{"en": "Continue with Google", "ru": "Продолжить через Google", "lv": "Turpināt ar Google"}),
		cb("forms", "googleDemoToast", map[string]any{"en": "Google sign-in isn't available in this demo yet.", "ru": "Вход через Google пока недоступен в этой демоверсии.", "lv": "Google pieteikšanās šajā demoversijā vēl nav pieejama."}),
		cb("forms", "tabRegister", map[string]any{"en": "Create account", "ru": "Создать аккаунт", "lv": "Izveidot kontu"}),
		cb("forms", "tabLogin", map[string]any{"en": "Log in", "ru": "Войти", "lv": "Pieteikties"}),
		cb("forms", "captionRegister", map[string]any{"en": "Your account keeps every itinerary, saved trip, and confirmation in one place.", "ru": "Ваш аккаунт хранит все маршруты, сохранённые поездки и подтверждения в одном месте.", "lv": "Jūsu kontā tiek glabāti visi maršruti, saglabātie ceļojumi un apstiprinājumi vienuviet."}),
		cb("forms", "captionLogin", map[string]any{"en": "Welcome back. Your trips are right where you left them.", "ru": "С возвращением. Ваши поездки там же, где вы их оставили.", "lv": "Laipni lūdzam atpakaļ. Jūsu ceļojumi ir tieši tur, kur tos atstājāt."}),
		cb("forms", "authHeadline1", map[string]any{"en": "Blurred world,", "ru": "Размытый мир,", "lv": "Izplūdusi pasaule,"}),
		cb("forms", "authHeadline2", map[string]any{"en": "clear plan.", "ru": "чёткий план.", "lv": "skaidrs plāns."}),
		cb("forms", "authAlt", map[string]any{"en": "Traveler portrait", "ru": "Портрет путешественника", "lv": "Ceļotāja portrets"}),

		cb("destinations", "heading", map[string]any{"en": "Tours & destinations", "ru": "Туры и направления", "lv": "Tūres un galamērķi"}),
		cb("destinations", "subtitle", map[string]any{"en": "{count} small-group trips · 6 continents", "ru": "{count} групповых туров · 6 континентов", "lv": "{count} nelielu grupu ceļojumi · 6 kontinenti"}),
		cb("destinations", "filteredCount", map[string]any{
			"en": "{count, plural, one {# trip} other {# trips}} in {where}",
			"ru": "{count, plural, one {# поездка} few {# поездки} many {# поездок} other {# поездок}} в {where}",
			"lv": "{count, plural, zero {# ceļojumu} one {# ceļojums} other {# ceļojumi}} - {where}",
		}),
		cb("destinations", "clearFilter", map[string]any{"en": "Clear filter", "ru": "Сбросить фильтр", "lv": "Notīrīt filtru"}),
		cb("destinations", "browseByDestination", map[string]any{"en": "Browse by destination", "ru": "Смотреть по направлениям", "lv": "Pārlūkot pēc galamērķa"}),
		cb("destinations", "noMatch", map[string]any{"en": "No trips match {where}.", "ru": "Поездок по запросу «{where}» не найдено.", "lv": "Nav ceļojumu, kas atbilst {where}."}),
		cb("destinations", "seeAll", map[string]any{"en": "See all destinations", "ru": "Смотреть все направления", "lv": "Skatīt visus galamērķus"}),
		cb("destinations", "sortBy", map[string]any{"en": "Sort by", "ru": "Сортировать по", "lv": "Kārtot pēc"}),
		cb("destinations", "sortRecommended", map[string]any{"en": "Recommended", "ru": "Рекомендуемые", "lv": "Ieteicamie"}),
		cb("destinations", "sortPriceAsc", map[string]any{"en": "Price: low to high", "ru": "Цена: по возрастанию", "lv": "Cena: no zemākās uz augstāko"}),
		cb("destinations", "sortPriceDesc", map[string]any{"en": "Price: high to low", "ru": "Цена: по убыванию", "lv": "Cena: no augstākās uz zemāko"}),
		cb("destinations", "sortRating", map[string]any{"en": "Top rated", "ru": "С высоким рейтингом", "lv": "Augstākais vērtējums"}),
		cb("destinations", "sortPopular", map[string]any{"en": "Most popular", "ru": "Самые популярные", "lv": "Populārākie"}),
		cb("destinations", "filters", map[string]any{"en": "Filters", "ru": "Фильтры", "lv": "Filtri"}),
		cb("destinations", "filterPrice", map[string]any{"en": "Price", "ru": "Цена", "lv": "Cena"}),
		cb("destinations", "filterDuration", map[string]any{"en": "Trip length", "ru": "Длительность поездки", "lv": "Ceļojuma ilgums"}),
		cb("destinations", "filterDurationValue", map[string]any{"en": "{min}–{max} days", "ru": "{min}–{max} дней", "lv": "{min}–{max} dienas"}),
		cb("destinations", "clearFilters", map[string]any{"en": "Clear all", "ru": "Сбросить всё", "lv": "Notīrīt visu"}),
		// city stays in English everywhere - see the doc comment on
		// seedContentBlocks for why. Only "detail" (country name + tour
		// count) is localised.
		cb("destinations", "cities", map[string]any{
			"en": []map[string]string{
				{"city": "Lisbon", "detail": "Portugal · 6 tours", "icon": "\U0001F68B"},
				{"city": "Kyoto", "detail": "Japan · 6 tours", "icon": "⛩️"},
				{"city": "Cape Town", "detail": "South Africa · 6 tours", "icon": "⛰️"},
				{"city": "Reykjavik", "detail": "Iceland · 6 tours", "icon": "\U0001F30B"},
				{"city": "Bali", "detail": "Indonesia · 6 tours", "icon": "\U0001F6D5"},
				{"city": "Marrakech", "detail": "Morocco · 6 tours", "icon": "\U0001F54C"},
				{"city": "Hanoi", "detail": "Vietnam · 6 tours", "icon": "\U0001F35C"},
				{"city": "Cusco", "detail": "Peru · 6 tours", "icon": "🏔️"},
				{"city": "Queenstown", "detail": "New Zealand · 6 tours", "icon": "🏞️"},
				{"city": "Prague", "detail": "Czechia · 6 tours", "icon": "\U0001F3F0"},
				{"city": "Paris", "detail": "France · 6 tours", "icon": "🗼"},
				{"city": "Rome", "detail": "Italy · 6 tours", "icon": "🏛️"},
				{"city": "Barcelona", "detail": "Spain · 6 tours", "icon": "🎨"},
				{"city": "London", "detail": "United Kingdom · 6 tours", "icon": "🎡"},
				{"city": "New York City", "detail": "United States · 6 tours", "icon": "🗽"},
				{"city": "Bangkok", "detail": "Thailand · 6 tours", "icon": "🛺"},
				{"city": "Dubai", "detail": "United Arab Emirates · 6 tours", "icon": "🏙️"},
				{"city": "Istanbul", "detail": "Turkey · 6 tours", "icon": "🛳️"},
				{"city": "Berlin", "detail": "Germany · 6 tours", "icon": "🧱"},
				{"city": "Rio de Janeiro", "detail": "Brazil · 6 tours", "icon": "🏖️"},
				{"city": "Cairo", "detail": "Egypt · 6 tours", "icon": "🔺"},
				{"city": "Amsterdam", "detail": "Netherlands · 6 tours", "icon": "🚲"},
				{"city": "Singapore", "detail": "Singapore · 6 tours", "icon": "🦁"},
				{"city": "Athens", "detail": "Greece · 6 tours", "icon": "🏺"},
			},
			"ru": []map[string]string{
				{"city": "Lisbon", "detail": "Португалия · 6 туров", "icon": "\U0001F68B"},
				{"city": "Kyoto", "detail": "Япония · 6 туров", "icon": "⛩️"},
				{"city": "Cape Town", "detail": "Южная Африка · 6 туров", "icon": "⛰️"},
				{"city": "Reykjavik", "detail": "Исландия · 6 туров", "icon": "\U0001F30B"},
				{"city": "Bali", "detail": "Индонезия · 6 туров", "icon": "\U0001F6D5"},
				{"city": "Marrakech", "detail": "Марокко · 6 туров", "icon": "\U0001F54C"},
				{"city": "Hanoi", "detail": "Вьетнам · 6 туров", "icon": "\U0001F35C"},
				{"city": "Cusco", "detail": "Перу · 6 туров", "icon": "🏔️"},
				{"city": "Queenstown", "detail": "Новая Зеландия · 6 туров", "icon": "🏞️"},
				{"city": "Prague", "detail": "Чехия · 6 туров", "icon": "\U0001F3F0"},
				{"city": "Paris", "detail": "Франция · 6 туров", "icon": "🗼"},
				{"city": "Rome", "detail": "Италия · 6 туров", "icon": "🏛️"},
				{"city": "Barcelona", "detail": "Испания · 6 туров", "icon": "🎨"},
				{"city": "London", "detail": "Великобритания · 6 туров", "icon": "🎡"},
				{"city": "New York City", "detail": "США · 6 туров", "icon": "🗽"},
				{"city": "Bangkok", "detail": "Таиланд · 6 туров", "icon": "🛺"},
				{"city": "Dubai", "detail": "ОАЭ · 6 туров", "icon": "🏙️"},
				{"city": "Istanbul", "detail": "Турция · 6 туров", "icon": "🛳️"},
				{"city": "Berlin", "detail": "Германия · 6 туров", "icon": "🧱"},
				{"city": "Rio de Janeiro", "detail": "Бразилия · 6 туров", "icon": "🏖️"},
				{"city": "Cairo", "detail": "Египет · 6 туров", "icon": "🔺"},
				{"city": "Amsterdam", "detail": "Нидерланды · 6 туров", "icon": "🚲"},
				{"city": "Singapore", "detail": "Сингапур · 6 туров", "icon": "🦁"},
				{"city": "Athens", "detail": "Греция · 6 туров", "icon": "🏺"},
			},
			"lv": []map[string]string{
				{"city": "Lisbon", "detail": "Portugāle · 6 tūres", "icon": "\U0001F68B"},
				{"city": "Kyoto", "detail": "Japāna · 6 tūres", "icon": "⛩️"},
				{"city": "Cape Town", "detail": "Dienvidāfrika · 6 tūres", "icon": "⛰️"},
				{"city": "Reykjavik", "detail": "Islande · 6 tūres", "icon": "\U0001F30B"},
				{"city": "Bali", "detail": "Indonēzija · 6 tūres", "icon": "\U0001F6D5"},
				{"city": "Marrakech", "detail": "Maroka · 6 tūres", "icon": "\U0001F54C"},
				{"city": "Hanoi", "detail": "Vjetnama · 6 tūres", "icon": "\U0001F35C"},
				{"city": "Cusco", "detail": "Peru · 6 tūres", "icon": "🏔️"},
				{"city": "Queenstown", "detail": "Jaunzēlande · 6 tūres", "icon": "🏞️"},
				{"city": "Prague", "detail": "Čehija · 6 tūres", "icon": "\U0001F3F0"},
				{"city": "Paris", "detail": "Francija · 6 tūres", "icon": "🗼"},
				{"city": "Rome", "detail": "Itālija · 6 tūres", "icon": "🏛️"},
				{"city": "Barcelona", "detail": "Spānija · 6 tūres", "icon": "🎨"},
				{"city": "London", "detail": "Lielbritānija · 6 tūres", "icon": "🎡"},
				{"city": "New York City", "detail": "ASV · 6 tūres", "icon": "🗽"},
				{"city": "Bangkok", "detail": "Taizeme · 6 tūres", "icon": "🛺"},
				{"city": "Dubai", "detail": "Apvienotie Arābu Emirāti · 6 tūres", "icon": "🏙️"},
				{"city": "Istanbul", "detail": "Turcija · 6 tūres", "icon": "🛳️"},
				{"city": "Berlin", "detail": "Vācija · 6 tūres", "icon": "🧱"},
				{"city": "Rio de Janeiro", "detail": "Brazīlija · 6 tūres", "icon": "🏖️"},
				{"city": "Cairo", "detail": "Ēģipte · 6 tūres", "icon": "🔺"},
				{"city": "Amsterdam", "detail": "Nīderlande · 6 tūres", "icon": "🚲"},
				{"city": "Singapore", "detail": "Singapūra · 6 tūres", "icon": "🦁"},
				{"city": "Athens", "detail": "Grieķija · 6 tūres", "icon": "🏺"},
			},
		}),
		cb("destinations", "categories", map[string]any{
			"en": []string{"Beach & coastal", "Mountain & trekking", "City breaks", "Cultural & heritage", "Wildlife & safari", "Luxury & wellness"},
			"ru": []string{"Пляж и побережье", "Горы и треккинг", "Городские поездки", "Культура и наследие", "Дикая природа и сафари", "Роскошь и велнес"},
			"lv": []string{"Pludmale un piekraste", "Kalni un pārgājieni", "Pilsētu ceļojumi", "Kultūra un mantojums", "Savvaļas daba un safari", "Luksuss un labsajūta"},
		}),

		cb("about", "title", map[string]any{
			"en": "We plan trips the way we'd want to travel ourselves.",
			"ru": "Мы планируем поездки так, как хотели бы путешествовать сами.",
			"lv": "Mēs plānojam ceļojumus tā, kā paši gribētu ceļot.",
		}),
		cb("about", "intro", map[string]any{
			"en": []string{
				"Farhaven started in 2014 as three friends splitting a spreadsheet of favorite trips. Today we design small-group and tailor-made itineraries, and every route is one we've walked ourselves.",
				"No packed buses, no commission-driven detours. We cap most groups at ten travelers and work with local guides who live where you're going.",
			},
			"ru": []string{
				"Farhaven начался в 2014 году как таблица любимых маршрутов трёх друзей. Сегодня мы разрабатываем групповые туры и туры на заказ, и каждый маршрут мы прошли сами.",
				"Никаких переполненных автобусов и остановок ради комиссии. Мы ограничиваем большинство групп десятью путешественниками и работаем с местными гидами, которые живут там, куда вы едете.",
			},
			"lv": []string{
				"Farhaven aizsākās 2014. gadā kā trīs draugu kopīga izklājlapa ar iecienītākajiem ceļojumiem. Šodien mēs izstrādājam nelielu grupu un pielāgotus maršrutus, un katru no tiem esam izstaigājuši paši.",
				"Bez pārpildītiem autobusiem, bez komisijas dēļ veiktiem apkārtceļiem. Lielāko daļu grupu ierobežojam līdz desmit ceļotājiem un sadarbojamies ar vietējiem gidiem, kas dzīvo tur, kurp dodaties.",
			},
		}),
		cb("about", "stats", map[string]any{
			"en": []map[string]string{
				{"value": "2014", "label": "Founded"},
				{"value": "12,000+", "label": "Travelers hosted"},
				{"value": "46", "label": "Countries covered"},
			},
			"ru": []map[string]string{
				{"value": "2014", "label": "Год основания"},
				{"value": "12 000+", "label": "Принятых путешественников"},
				{"value": "46", "label": "Охваченных стран"},
			},
			"lv": []map[string]string{
				{"value": "2014", "label": "Dibināšanas gads"},
				{"value": "12 000+", "label": "Uzņemti ceļotāji"},
				{"value": "46", "label": "Aptvertas valstis"},
			},
		}),
		cb("about", "values", map[string]any{
			"en": []map[string]string{
				{"title": "Local expertise", "text": "Every guide lives where your trip happens."},
				{"title": "Small groups", "text": "Most trips are capped at ten travelers."},
				{"title": "Fair pricing", "text": "No commission-driven detours or hidden fees."},
			},
			"ru": []map[string]string{
				{"title": "Местная экспертиза", "text": "Каждый гид живёт там, где проходит ваша поездка."},
				{"title": "Небольшие группы", "text": "Большинство поездок ограничены десятью путешественниками."},
				{"title": "Честные цены", "text": "Никаких остановок ради комиссии и скрытых платежей."},
			},
			"lv": []map[string]string{
				{"title": "Vietējā pieredze", "text": "Katrs gids dzīvo tur, kur notiek jūsu ceļojums."},
				{"title": "Nelielas grupas", "text": "Lielākā daļa ceļojumu ir ierobežoti līdz desmit ceļotājiem."},
				{"title": "Godīgas cenas", "text": "Bez komisijas dēļ veiktiem apkārtceļiem vai slēptām maksām."},
			},
		}),

		cb("contact", "kicker", map[string]any{"en": "Questions · bookings · guiding", "ru": "Вопросы · бронирования · сопровождение", "lv": "Jautājumi · rezervācijas · pavadīšana"}),
		cb("contact", "title", map[string]any{"en": "Contact us", "ru": "Свяжитесь с нами", "lv": "Sazinieties ar mums"}),
		cb("contact", "panelKicker", map[string]any{"en": "Get in touch", "ru": "Свяжитесь с нами", "lv": "Sazinieties"}),
		cb("contact", "panelTitle", map[string]any{"en": "Tell us about the trip.", "ru": "Расскажите нам о поездке.", "lv": "Pastāstiet mums par ceļojumu."}),
		cb("contact", "photoAlt", map[string]any{"en": "Two travellers comparing notes", "ru": "Два путешественника сверяют заметки", "lv": "Divi ceļotāji salīdzina piezīmes"}),
		cb("contact", "details", map[string]any{
			"en": []map[string]string{
				{"label": "Address", "value": "128 Harbor Street, Lisbon, Portugal"},
				{"label": "Phone", "value": "+351 21 555 0134"},
				{"label": "Email", "value": "hello@farhaven.example"},
				{"label": "Hours", "value": "Mon-Fri, 9:00-18:00 WET"},
			},
			"ru": []map[string]string{
				{"label": "Адрес", "value": "128 Harbor Street, Lisbon, Portugal"},
				{"label": "Телефон", "value": "+351 21 555 0134"},
				{"label": "Эл. почта", "value": "hello@farhaven.example"},
				{"label": "Часы работы", "value": "Пн–Пт, 9:00–18:00 (WET)"},
			},
			"lv": []map[string]string{
				{"label": "Adrese", "value": "128 Harbor Street, Lisbon, Portugal"},
				{"label": "Tālrunis", "value": "+351 21 555 0134"},
				{"label": "E-pasts", "value": "hello@farhaven.example"},
				{"label": "Darba laiks", "value": "P–Pk, 9:00–18:00 (WET)"},
			},
		}),
		// Each link carries its own href now (not just a label) - the previous
		// shape was a bare label string matched against a frontend English-only
		// LINK_HREFS map, which silently produced dead "#" links on ru/lv since
		// the label arriving at runtime was already localized. Fixed alongside
		// adding the Cookie policy link so it doesn't inherit the same bug.
		cb("footer", "columns", map[string]any{
			"en": []map[string]any{
				{"title": "Company", "links": []map[string]string{{"label": "About us", "href": "/about"}, {"label": "Journal", "href": "/journal"}, {"label": "Contact", "href": "/contact"}}},
				{"title": "Support", "links": []map[string]string{{"label": "Help center", "href": "/help"}, {"label": "Cancellation options", "href": "/cancellations"}, {"label": "Trust & safety", "href": "/trust-safety"}}},
				{"title": "Legal", "links": []map[string]string{{"label": "Privacy policy", "href": "/privacy"}, {"label": "Terms of service", "href": "/terms"}, {"label": "Cookie policy", "href": "/cookies"}, {"label": "Accessibility", "href": "/accessibility"}}},
			},
			"ru": []map[string]any{
				{"title": "Компания", "links": []map[string]string{{"label": "О нас", "href": "/about"}, {"label": "Журнал", "href": "/journal"}, {"label": "Контакты", "href": "/contact"}}},
				{"title": "Поддержка", "links": []map[string]string{{"label": "Центр помощи", "href": "/help"}, {"label": "Условия отмены", "href": "/cancellations"}, {"label": "Доверие и безопасность", "href": "/trust-safety"}}},
				{"title": "Правовая информация", "links": []map[string]string{{"label": "Политика конфиденциальности", "href": "/privacy"}, {"label": "Условия использования", "href": "/terms"}, {"label": "Политика cookie", "href": "/cookies"}, {"label": "Доступность", "href": "/accessibility"}}},
			},
			"lv": []map[string]any{
				{"title": "Uzņēmums", "links": []map[string]string{{"label": "Par mums", "href": "/about"}, {"label": "Žurnāls", "href": "/journal"}, {"label": "Kontakti", "href": "/contact"}}},
				{"title": "Atbalsts", "links": []map[string]string{{"label": "Palīdzības centrs", "href": "/help"}, {"label": "Atcelšanas nosacījumi", "href": "/cancellations"}, {"label": "Uzticamība un drošība", "href": "/trust-safety"}}},
				{"title": "Juridiskā informācija", "links": []map[string]string{{"label": "Privātuma politika", "href": "/privacy"}, {"label": "Pakalpojumu noteikumi", "href": "/terms"}, {"label": "Sīkfailu politika", "href": "/cookies"}, {"label": "Piekļūstamība", "href": "/accessibility"}}},
			},
		}),

		cb("help", "title", map[string]any{"en": "Help center", "ru": "Центр помощи", "lv": "Palīdzības centrs"}),
		cb("help", "intro", map[string]any{"en": "Answers to the questions we hear most. Can't find yours? Reach us at {email}.", "ru": "Ответы на самые частые вопросы. Не нашли свой? Напишите нам на {email}.", "lv": "Atbildes uz biežāk uzdotajiem jautājumiem. Neatradāt savu? Sazinieties ar mums {email}."}),
		cb("help", "stuck", map[string]any{"en": "Still stuck? Our team replies within one business day.", "ru": "Всё ещё нужна помощь? Наша команда отвечает в течение одного рабочего дня.", "lv": "Joprojām neskaidrs? Mūsu komanda atbild viena darba dienas laikā."}),
		cb("help", "contactCta", map[string]any{"en": "Contact us", "ru": "Свяжитесь с нами", "lv": "Sazinieties ar mums"}),
		cb("help", "faqs", map[string]any{
			"en": []map[string]string{
				{"question": "How do I book a trip?", "answer": "Pick a tour or build a tailor-made itinerary, then reserve your spot with a deposit. We confirm availability and send a full payment schedule within one business day."},
				{"question": "Can I change my travel dates after booking?", "answer": "Yes, most trips can be rescheduled once for free up to 30 days before departure. See Cancellation options for the exact windows on your trip."},
				{"question": "What's included in the price?", "answer": "Accommodation, listed activities, local guides, and the transport described in the itinerary. Flights, travel insurance, and personal spending are not included unless stated."},
				{"question": "Do you offer group discounts?", "answer": "Groups of six or more travelling together get a discount applied automatically at checkout. Contact us for private group departures."},
				{"question": "How do I reach a guide during my trip?", "answer": "Every traveler gets a local emergency number and a shared itinerary with their guide's contact details before departure."},
			},
			"ru": []map[string]string{
				{"question": "Как забронировать поездку?", "answer": "Выберите тур или составьте маршрут на заказ, затем забронируйте место, внеся депозит. Мы подтвердим наличие мест и вышлем полный график оплаты в течение одного рабочего дня."},
				{"question": "Можно ли изменить даты поездки после бронирования?", "answer": "Да, большинство поездок можно один раз бесплатно перенести не позднее чем за 30 дней до отправления. Точные сроки для вашей поездки смотрите в разделе «Условия отмены»."},
				{"question": "Что входит в стоимость?", "answer": "Проживание, указанные активности, местные гиды и транспорт, описанный в маршруте. Авиаперелёты, страховка и личные расходы не включены, если не указано иное."},
				{"question": "Предоставляете ли вы групповые скидки?", "answer": "Для групп от шести человек скидка применяется автоматически при оформлении. По вопросам частных групповых поездок свяжитесь с нами."},
				{"question": "Как связаться с гидом во время поездки?", "answer": "Каждый путешественник получает местный номер экстренной связи и общий маршрут с контактами гида ещё до отправления."},
			},
			"lv": []map[string]string{
				{"question": "Kā rezervēt ceļojumu?", "answer": "Izvēlieties tūri vai izveidojiet pielāgotu maršrutu, tad rezervējiet savu vietu ar depozītu. Mēs apstiprināsim pieejamību un nosūtīsim pilnu maksājumu grafiku viena darba dienas laikā."},
				{"question": "Vai varu mainīt ceļojuma datumus pēc rezervēšanas?", "answer": "Jā, lielāko daļu ceļojumu var vienu reizi bezmaksas pārcelt līdz 30 dienām pirms izbraukšanas. Precīzus termiņus savam ceļojumam skatiet sadaļā «Atcelšanas nosacījumi»."},
				{"question": "Kas iekļauts cenā?", "answer": "Izmitināšana, norādītās aktivitātes, vietējie gidi un maršrutā aprakstītais transports. Aviobiļetes, ceļojumu apdrošināšana un personīgie izdevumi nav iekļauti, ja vien nav norādīts citādi."},
				{"question": "Vai piedāvājat grupu atlaides?", "answer": "Grupām no sešiem vai vairāk ceļotājiem atlaide tiek piemērota automātiski noformēšanas laikā. Sazinieties ar mums par privātām grupu izbraukšanām."},
				{"question": "Kā sazināties ar gidu ceļojuma laikā?", "answer": "Katrs ceļotājs pirms izbraukšanas saņem vietējo ārkārtas numuru un kopīgu maršrutu ar gida kontaktinformāciju."},
			},
		}),

		cb("cancellations", "title", map[string]any{"en": "Cancellation options", "ru": "Условия отмены", "lv": "Atcelšanas nosacījumi"}),
		cb("cancellations", "intro", map[string]any{"en": "How much of your payment is refunded depends on how close to departure you cancel.", "ru": "Сумма возврата зависит от того, как близко к дате отправления вы отменяете поездку.", "lv": "Atmaksas apmērs ir atkarīgs no tā, cik tuvu izbraukšanas datumam jūs atceļat."}),
		cb("cancellations", "reschedule", map[string]any{"en": "Instead of cancelling, most trips can be rescheduled once for free up to 30 days before departure. Contact us and we'll move your booking to a new date at no extra cost.", "ru": "Вместо отмены большинство поездок можно один раз бесплатно перенести не позднее чем за 30 дней до отправления. Свяжитесь с нами, и мы перенесём бронирование на новую дату без дополнительной платы.", "lv": "Tā vietā, lai atceltu, lielāko daļu ceļojumu var vienu reizi bezmaksas pārcelt līdz 30 dienām pirms izbraukšanas. Sazinieties ar mums, un mēs pārcelsim jūsu rezervāciju uz jaunu datumu bez papildu maksas."}),
		cb("cancellations", "tiers", map[string]any{
			"en": []map[string]string{
				{"window": "30+ days before departure", "refund": "Full refund", "detail": "Cancel for any reason and get 100% of what you've paid back."},
				{"window": "15-29 days before departure", "refund": "50% refund", "detail": "Half of the trip cost is refunded; the deposit covers guide and lodging holds already made."},
				{"window": "0-14 days before departure", "refund": "No refund", "detail": "Bookings this close to departure are non-refundable, but can usually be rescheduled instead."},
			},
			"ru": []map[string]string{
				{"window": "За 30+ дней до отправления", "refund": "Полный возврат", "detail": "Отмените по любой причине и получите обратно 100% уплаченной суммы."},
				{"window": "За 15–29 дней до отправления", "refund": "Возврат 50%", "detail": "Возвращается половина стоимости поездки; депозит покрывает уже сделанные брони гида и проживания."},
				{"window": "За 0–14 дней до отправления", "refund": "Без возврата", "detail": "Бронирования настолько близко к отправлению не возвращаются, но обычно их можно перенести."},
			},
			"lv": []map[string]string{
				{"window": "30+ dienas pirms izbraukšanas", "refund": "Pilna atmaksa", "detail": "Atceliet jebkāda iemesla dēļ un saņemiet atpakaļ 100% no samaksātās summas."},
				{"window": "15-29 dienas pirms izbraukšanas", "refund": "50% atmaksa", "detail": "Tiek atmaksāta puse no ceļojuma izmaksām; depozīts sedz jau veiktās gida un izmitināšanas rezervācijas."},
				{"window": "0-14 dienas pirms izbraukšanas", "refund": "Bez atmaksas", "detail": "Rezervācijas tik tuvu izbraukšanai atmaksai nepakļaujas, taču parasti tās var pārcelt."},
			},
		}),

		cb("trust", "title", map[string]any{"en": "Trust & safety", "ru": "Доверие и безопасность", "lv": "Uzticamība un drošība"}),
		cb("trust", "intro", map[string]any{"en": "We put the same checks in place we'd want as travelers ourselves: vetted guides, secure payments, and someone reachable at any hour while you're on a trip.", "ru": "Мы применяем те же проверки, которые хотели бы видеть сами как путешественники: проверенные гиды, безопасные платежи и круглосуточная связь во время поездки.", "lv": "Mēs ieviešam tādas pašas pārbaudes, kādas paši vēlētos kā ceļotāji: pārbaudīti gidi, droši maksājumi un iespēja sazināties jebkurā stundā ceļojuma laikā."}),
		cb("trust", "pillars", map[string]any{
			"en": []map[string]string{
				{"title": "Vetted local guides", "text": "Every guide is interviewed, background-checked, and re-certified each year."},
				{"title": "Secure payments", "text": "Payments are processed by PCI-compliant providers, and we never store card details."},
				{"title": "24/7 traveler support", "text": "A real person is reachable by phone or chat at any hour during an active trip."},
				{"title": "Transparent reviews", "text": "Ratings come only from travelers who completed a booked trip with us."},
			},
			"ru": []map[string]string{
				{"title": "Проверенные местные гиды", "text": "Каждый гид проходит собеседование, проверку биографии и ежегодную повторную сертификацию."},
				{"title": "Безопасные платежи", "text": "Платежи обрабатываются провайдерами, соответствующими стандарту PCI, мы никогда не храним данные карт."},
				{"title": "Поддержка путешественников 24/7", "text": "Живой человек доступен по телефону или в чате в любое время во время активной поездки."},
				{"title": "Прозрачные отзывы", "text": "Оценки оставляют только путешественники, завершившие забронированную поездку с нами."},
			},
			"lv": []map[string]string{
				{"title": "Pārbaudīti vietējie gidi", "text": "Katrs gids iziet interviju, biogrāfijas pārbaudi un ikgadēju atkārtotu sertifikāciju."},
				{"title": "Droši maksājumi", "text": "Maksājumus apstrādā PCI standartam atbilstoši pakalpojumu sniedzēji, un mēs nekad neglabājam kartes datus."},
				{"title": "Ceļotāju atbalsts 24/7", "text": "Reāls cilvēks ir sasniedzams pa tālruni vai tērzēšanā jebkurā laikā aktīva ceļojuma laikā."},
				{"title": "Caurspīdīgas atsauksmes", "text": "Vērtējumus sniedz tikai ceļotāji, kuri pabeiguši pie mums rezervētu ceļojumu."},
			},
		}),

		cb("sitemap", "title", map[string]any{"en": "Sitemap", "ru": "Карта сайта", "lv": "Vietnes karte"}),
		cb("sitemap", "intro", map[string]any{"en": "Every page on Farhaven, in one place.", "ru": "Все страницы Farhaven в одном месте.", "lv": "Visas Farhaven lapas vienuviet."}),

		cb("accessibility", "title", map[string]any{"en": "Accessibility", "ru": "Доступность", "lv": "Piekļūstamība"}),
		cb("accessibility", "p1", map[string]any{"en": "We want everyone to be able to browse tours, read the journal, and book a trip on this site, regardless of ability. We work toward conformance with WCAG 2.1 level AA across our pages: keyboard navigation, sufficient color contrast, and screen-reader-friendly markup.", "ru": "Мы хотим, чтобы каждый мог просматривать туры, читать журнал и бронировать поездки на этом сайте, независимо от возможностей. Мы стремимся соответствовать уровню WCAG 2.1 AA на всех страницах: навигация с клавиатуры, достаточная контрастность цветов и разметка, удобная для программ чтения с экрана.", "lv": "Mēs vēlamies, lai ikviens varētu pārlūkot tūres, lasīt žurnālu un rezervēt ceļojumu šajā vietnē, neatkarīgi no spējām. Mēs strādājam pie atbilstības WCAG 2.1 AA līmenim visās mūsu lapās: navigācija ar tastatūru, pietiekams krāsu kontrasts un ekrāna lasītājiem draudzīgs marķējums."}),
		cb("accessibility", "p2", map[string]any{"en": "This is an ongoing effort. If you run into a page or feature that isn't accessible to you, we want to know so we can fix it.", "ru": "Это постоянная работа. Если вы столкнулись со страницей или функцией, недоступной для вас, сообщите нам, мы это исправим.", "lv": "Šis ir nepārtraukts process. Ja saskaraties ar lapu vai funkciju, kas jums nav pieejama, mēs vēlamies par to zināt, lai to labotu."}),
		cb("accessibility", "p3", map[string]any{"en": "Reach us at {email} with the page and a description of the issue, and we'll get back to you.", "ru": "Напишите нам на {email}, указав страницу и описание проблемы, и мы свяжемся с вами.", "lv": "Sazinieties ar mums {email}, norādot lapu un problēmas aprakstu, un mēs sazināsimies ar jums."}),

		cb("notFound", "label", map[string]any{"en": "404", "ru": "404", "lv": "404"}),
		cb("notFound", "title", map[string]any{"en": "Lost your way?", "ru": "Заблудились?", "lv": "Apmaldījāties?"}),
		cb("notFound", "body", map[string]any{"en": "This page wandered off the map. Head back and pick up the trail.", "ru": "Эта страница ушла с карты. Вернитесь назад и продолжите путь.", "lv": "Šī lapa ir pazudusi no kartes. Dodieties atpakaļ un turpiniet ceļu."}),
		cb("notFound", "cta", map[string]any{"en": "Back home", "ru": "На главную", "lv": "Atpakaļ uz sākumu"}),

		cb("legal", "privacyTitle", map[string]any{"en": "Privacy policy", "ru": "Политика конфиденциальности", "lv": "Privātuma politika"}),
		cb("legal", "privacyUpdated", map[string]any{"en": "Last updated August 2026.", "ru": "Последнее обновление: август 2026 г.", "lv": "Pēdējoreiz atjaunināts 2026. gada augustā."}),
		cb("legal", "termsTitle", map[string]any{"en": "Terms of service", "ru": "Условия использования", "lv": "Pakalpojumu noteikumi"}),
		cb("legal", "termsUpdated", map[string]any{"en": "Last updated August 2026.", "ru": "Последнее обновление: август 2026 г.", "lv": "Pēdējoreiz atjaunināts 2026. gada augustā."}),
		cb("legal", "privacySections", map[string]any{
			"en": []map[string]string{
				{"title": "What we collect", "text": "Your name, email, and travel preferences when you register or book, plus basic usage data (pages viewed, device type) to keep the site working well."},
				{"title": "How we use it", "text": "To process bookings, send trip-related updates, and personalize the tours and destinations we show you. We don't sell your data to third parties."},
				{"title": "Sharing with partners", "text": "Local guides and accommodation partners only receive the booking details needed to host your trip, never your full account information. Cloudflare (Turnstile, the anti-bot check on our sign-up, contact and newsletter forms) receives the technical data needed to run that check, such as your IP address and browser details, when you submit one of those forms."},
				{"title": "Your rights", "text": "You can request a copy of your data, ask us to correct it, or delete your account at any time from your profile settings or by contacting us."},
				{"title": "Cookies", "text": "We use essential cookies to keep you signed in and, only if you accept them in the cookie banner, Google Analytics cookies to understand which pages are useful. Google receives that usage data. See the cookie policy for details. You can disable non-essential cookies in your browser at any time."},
			},
			"ru": []map[string]string{
				{"title": "Что мы собираем", "text": "Ваше имя, адрес электронной почты и предпочтения в поездках при регистрации или бронировании, а также базовые данные об использовании сайта (просмотренные страницы, тип устройства), чтобы сайт работал корректно."},
				{"title": "Как мы это используем", "text": "Для обработки бронирований, отправки обновлений о поездках и персонализации туров и направлений, которые мы вам показываем. Мы не продаём ваши данные третьим лицам."},
				{"title": "Обмен с партнёрами", "text": "Местные гиды и партнёры по размещению получают только те данные бронирования, которые нужны для проведения поездки, но никогда полную информацию об аккаунте. Cloudflare (Turnstile, защита от ботов на формах регистрации, обратной связи и подписки) получает технические данные, необходимые для этой проверки, например IP-адрес и сведения о браузере, когда вы отправляете одну из этих форм."},
				{"title": "Ваши права", "text": "Вы можете запросить копию своих данных, попросить их исправить или удалить аккаунт в любое время через настройки профиля или связавшись с нами."},
				{"title": "Файлы cookie", "text": "Мы используем обязательные файлы cookie, чтобы сохранять вход в аккаунт, и, только если вы примете их в баннере cookie, аналитические cookie Google Analytics, чтобы понимать, какие страницы полезны. Эти данные об использовании получает Google. Подробности в политике использования cookie. Вы можете в любой момент отключить необязательные cookie в браузере."},
			},
			"lv": []map[string]string{
				{"title": "Ko mēs apkopojam", "text": "Jūsu vārdu, e-pastu un ceļojumu preferences, kad reģistrējaties vai veicat rezervāciju, kā arī pamata lietošanas datus (apskatītās lapas, ierīces veids), lai vietne darbotos labi."},
				{"title": "Kā mēs to izmantojam", "text": "Lai apstrādātu rezervācijas, sūtītu ar ceļojumu saistītus jaunumus un personalizētu jums rādītās tūres un galamērķus. Mēs nepārdodam jūsu datus trešajām pusēm."},
				{"title": "Kopīgošana ar partneriem", "text": "Vietējie gidi un izmitināšanas partneri saņem tikai to rezervācijas informāciju, kas nepieciešama jūsu ceļojuma nodrošināšanai, nekad pilnu konta informāciju. Cloudflare (Turnstile, robotu pārbaude mūsu reģistrācijas, saziņas un abonēšanas veidlapās) saņem tehniskos datus, kas nepieciešami šīs pārbaudes veikšanai, piemēram, jūsu IP adresi un pārlūka informāciju, kad iesniedzat kādu no šīm veidlapām."},
				{"title": "Jūsu tiesības", "text": "Jūs jebkurā laikā varat pieprasīt savu datu kopiju, lūgt tos labot vai dzēst savu kontu profila iestatījumos vai sazinoties ar mums."},
				{"title": "Sīkfaili", "text": "Mēs izmantojam nepieciešamos sīkfailus, lai jūs paliktu pieteicies, un tikai tad, ja tos pieņemat sīkfailu baneri, Google Analytics sīkfailus, lai saprastu, kuras lapas ir noderīgas. Šos lietošanas datus saņem Google. Sīkāku informāciju skatiet sīkfailu politikā. Jūs jebkurā laikā varat atspējot nebūtiskos sīkfailus savā pārlūkā."},
			},
		}),
		cb("legal", "termsSections", map[string]any{
			"en": []map[string]string{
				{"title": "Bookings", "text": "A booking is confirmed once your deposit is received. Prices are per person and may change until the deposit is paid, but are locked in after confirmation."},
				{"title": "Payments", "text": "The remaining balance is due 30 days before departure unless stated otherwise. We accept major cards; payments are processed by PCI-compliant third parties."},
				{"title": "Cancellations & changes", "text": "Refund amounts depend on how close to departure you cancel. See our Cancellation options page for the exact windows."},
				{"title": "Traveler conduct", "text": "Travelers are expected to follow guide instructions and local laws. We reserve the right to remove a traveler from a trip without refund for unsafe or disruptive behavior."},
				{"title": "Liability", "text": "We work with vetted local operators but aren't liable for delays, weather, or third-party service disruptions outside our control. Travel insurance is strongly recommended."},
				{"title": "Changes to these terms", "text": "We may update these terms occasionally; the version in effect at the time of your booking applies to that trip."},
			},
			"ru": []map[string]string{
				{"title": "Бронирования", "text": "Бронирование подтверждается после получения депозита. Цены указаны за человека и могут меняться до внесения депозита, но фиксируются после подтверждения."},
				{"title": "Платежи", "text": "Оставшаяся сумма подлежит оплате за 30 дней до отправления, если не указано иное. Мы принимаем основные карты; платежи обрабатываются третьими сторонами, соответствующими стандарту PCI."},
				{"title": "Отмены и изменения", "text": "Сумма возврата зависит от того, как близко к отправлению вы отменяете поездку. Точные сроки смотрите на странице «Условия отмены»."},
				{"title": "Поведение путешественников", "text": "От путешественников ожидается соблюдение указаний гида и местных законов. Мы оставляем за собой право удалить путешественника из поездки без возврата средств за небезопасное или деструктивное поведение."},
				{"title": "Ответственность", "text": "Мы работаем с проверенными местными операторами, но не несём ответственности за задержки, погодные условия или сбои услуг третьих сторон вне нашего контроля. Настоятельно рекомендуем оформить страховку."},
				{"title": "Изменения условий", "text": "Мы можем время от времени обновлять эти условия; к вашей поездке применяется версия, действовавшая на момент бронирования."},
			},
			"lv": []map[string]string{
				{"title": "Rezervācijas", "text": "Rezervācija tiek apstiprināta pēc depozīta saņemšanas. Cenas ir norādītas par personu un var mainīties līdz depozīta samaksai, taču tiek fiksētas pēc apstiprināšanas."},
				{"title": "Maksājumi", "text": "Atlikusī summa jāsamaksā 30 dienas pirms izbraukšanas, ja vien nav norādīts citādi. Mēs pieņemam galvenās kartes; maksājumus apstrādā PCI standartam atbilstošas trešās puses."},
				{"title": "Atcelšana un izmaiņas", "text": "Atmaksas summa ir atkarīga no tā, cik tuvu izbraukšanai jūs atceļat. Precīzus termiņus skatiet lapā «Atcelšanas nosacījumi»."},
				{"title": "Ceļotāju uzvedība", "text": "No ceļotājiem tiek gaidīts, ka viņi ievēros gida norādījumus un vietējos likumus. Mēs paturam tiesības izraidīt ceļotāju no ceļojuma bez atmaksas par nedrošu vai traucējošu uzvedību."},
				{"title": "Atbildība", "text": "Mēs sadarbojamies ar pārbaudītiem vietējiem operatoriem, taču neesam atbildīgi par kavējumiem, laikapstākļiem vai trešo pušu pakalpojumu traucējumiem, kas ir ārpus mūsu kontroles. Ļoti iesakām ceļojumu apdrošināšanu."},
				{"title": "Šo noteikumu izmaiņas", "text": "Mēs laiku pa laikam varam atjaunināt šos noteikumus; jūsu ceļojumam attiecas versija, kas bija spēkā rezervēšanas brīdī."},
			},
		}),
		cb("legal", "cookiesTitle", map[string]any{"en": "Cookie policy", "ru": "Политика использования cookie", "lv": "Sīkfailu politika"}),
		cb("legal", "cookiesUpdated", map[string]any{"en": "Last updated September 2026.", "ru": "Последнее обновление: сентябрь 2026 г.", "lv": "Pēdējoreiz atjaunināts 2026. gada septembrī."}),
		cb("legal", "cookieSettingsButton", map[string]any{"en": "Manage cookie preferences", "ru": "Управлять настройками cookie", "lv": "Pārvaldīt sīkfailu iestatījumus"}),
		cb("legal", "cookiesSections", map[string]any{
			"en": []map[string]string{
				{"title": "What this covers", "text": "Cookies and similar technologies (like your browser's local storage) that Farhaven or the services we embed may set when you visit."},
				{"title": "Strictly necessary", "text": "Keep you signed in, remember your session, carry security tokens, and remember your light/dark theme. Stored in your browser's local storage rather than a cookie. The sign-up, contact and newsletter forms also run Cloudflare Turnstile, an anti-bot check that keeps them safe; it loads only when you submit one of them. The site can't function without these, so they aren't part of the consent choice below."},
				{"title": "Functional", "text": "Remembers your chosen display currency in a cookie. Rejecting it just means we fall back to USD and ask again next visit."},
				{"title": "Analytics & advertising", "text": "With your consent we use Google Analytics to count visits and see which pages are useful. It sets the cookies _ga and _ga_GR9V9F04KL (kept up to two years) and sends page views plus basic device and browser data to Google. Nothing loads until you accept the Analytics category in the banner, and rejecting it or withdrawing later stops it. We don't run advertising or third-party advertising cookies."},
				{"title": "Your choice", "text": "We use CookieYes, a third-party consent management platform, to show the banner on first visit and record your choice (it sets its own cookie to remember that record). Use the button below to reopen it and change your choice at any time. Rejecting Functional doesn't affect the strictly necessary items above. You can also block or delete cookies and local storage in your browser's own settings."},
				{"title": "Changes to this policy", "text": "We may update this page as the site's use of cookies changes; the version in effect when you last gave consent is the one that applied to that consent."},
			},
			"ru": []map[string]string{
				{"title": "Что описывает эта страница", "text": "Файлы cookie и похожие технологии (например, локальное хранилище браузера), которые Farhaven или встроенные сервисы могут использовать при посещении сайта."},
				{"title": "Строго необходимые", "text": "Сохраняют вход в аккаунт, сессию, токены безопасности и вашу светлую/тёмную тему. Хранятся в локальном хранилище браузера, а не в cookie. Формы регистрации, обратной связи и подписки также запускают Cloudflare Turnstile, проверку от ботов, которая их защищает; он загружается только при отправке одной из этих форм. Без них сайт не может работать, поэтому они не входят в выбор согласия ниже."},
				{"title": "Функциональные", "text": "Запоминают выбранную вами валюту отображения в cookie-файле. Отказ от них означает, что мы вернёмся к USD и спросим снова при следующем визите."},
				{"title": "Аналитика и реклама", "text": "С вашего согласия мы используем Google Analytics, чтобы считать визиты и понимать, какие страницы полезны. Он устанавливает cookie _ga и _ga_GR9V9F04KL (хранятся до двух лет) и передаёт Google данные о просмотрах страниц, а также базовые данные об устройстве и браузере. Пока вы не примете категорию «Аналитика» в баннере, ничего не загружается, а отказ или последующий отзыв согласия останавливает сбор. Рекламных и сторонних рекламных cookie мы не используем."},
				{"title": "Ваш выбор", "text": "Мы используем CookieYes, стороннюю платформу управления согласием, чтобы показывать баннер при первом посещении и записывать ваш выбор (она устанавливает собственный cookie для хранения этой записи). Используйте кнопку ниже, чтобы открыть его снова и изменить выбор в любой момент. Отказ от функциональных cookie не влияет на строго необходимые пункты выше. Вы также можете заблокировать или удалить cookie и локальное хранилище в настройках браузера."},
				{"title": "Изменения этой политики", "text": "Мы можем обновлять эту страницу по мере изменения использования cookie на сайте; версия, действовавшая на момент вашего последнего согласия, применяется к этому согласию."},
			},
			"lv": []map[string]string{
				{"title": "Ko aptver šī lapa", "text": "Sīkfailus un līdzīgas tehnoloģijas (piemēram, jūsu pārlūka lokālo krātuvi), ko Farhaven vai iegultie pakalpojumi var iestatīt, kad apmeklējat vietni."},
				{"title": "Obligāti nepieciešamie", "text": "Notur jūs pieteiktu, atceras jūsu sesiju, pārnēsā drošības marķierus un atceras jūsu gaišo/tumšo tēmu. Tiek glabāti pārlūka lokālajā krātuvē, nevis sīkfailā. Reģistrācijas, saziņas un abonēšanas veidlapas palaiž arī Cloudflare Turnstile, robotu pārbaudi, kas tās aizsargā; tā tiek ielādēta tikai, iesniedzot kādu no šīm veidlapām. Bez tiem vietne nevar darboties, tāpēc tie nav iekļauti tālāk esošajā piekrišanas izvēlē."},
				{"title": "Funkcionālie", "text": "Sīkfailā atceras jūsu izvēlēto attēlošanas valūtu. Noraidot to, mēs vienkārši atgriežamies pie USD un jautāsim vēlreiz nākamajā apmeklējumā."},
				{"title": "Analītika un reklāma", "text": "Ar jūsu piekrišanu mēs izmantojam Google Analytics, lai skaitītu apmeklējumus un saprastu, kuras lapas ir noderīgas. Tas iestata sīkfailus _ga un _ga_GR9V9F04KL (glabājas līdz diviem gadiem) un sūta Google lapu skatījumus, kā arī pamata ierīces un pārlūka datus. Kamēr baneri nepieņemat kategoriju «Analītika», nekas netiek ielādēts, un noraidīšana vai vēlāka piekrišanas atsaukšana to aptur. Mēs neizmantojam reklāmas vai trešo pušu reklāmas sīkfailus."},
				{"title": "Jūsu izvēle", "text": "Mēs izmantojam CookieYes, trešās puses piekrišanas pārvaldības platformu, lai pirmajā apmeklējumā parādītu baneri un ierakstītu jūsu izvēli (tā iestata savu sīkfailu, lai atcerētos šo ierakstu). Izmantojiet zemāk esošo pogu, lai to atkārtoti atvērtu un jebkurā laikā mainītu savu izvēli. Funkcionālo sīkfailu noraidīšana neietekmē iepriekš minētos obligāti nepieciešamos elementus. Sīkfailus un lokālo krātuvi varat arī bloķēt vai dzēst pārlūka iestatījumos."},
				{"title": "Šīs politikas izmaiņas", "text": "Mēs varam atjaunināt šo lapu, mainoties vietnes sīkfailu izmantošanai; jūsu pēdējās piekrišanas brīdī spēkā esošā versija attiecas uz šo piekrišanu."},
			},
		}),
		cb("seo", "cookies", map[string]any{
			"en": map[string]string{
				"title":       "Cookie policy",
				"description": "What cookies and local storage Farhaven uses, why, and how to accept or reject non-essential ones at any time.",
			},
			"ru": map[string]string{
				"title":       "Политика использования cookie",
				"description": "Какие cookie и локальное хранилище использует Farhaven, зачем, и как в любой момент принять или отклонить необязательные из них.",
			},
			"lv": map[string]string{
				"title":       "Sīkfailu politika",
				"description": "Kādus sīkfailus un lokālo krātuvi izmanto Farhaven, kāpēc, un kā jebkurā laikā pieņemt vai noraidīt nebūtiskos.",
			},
		}),
		cb("sitemap", "sections", map[string]any{
			"en": []map[string]any{
				{"title": "Explore", "links": []map[string]string{{"label": "Home", "href": "/"}, {"label": "Destinations", "href": "/destinations"}, {"label": "Journal", "href": "/journal"}}},
				{"title": "Company", "links": []map[string]string{{"label": "About us", "href": "/about"}, {"label": "Contact", "href": "/contact"}}},
				{"title": "Support", "links": []map[string]string{{"label": "Help center", "href": "/help"}, {"label": "Cancellation options", "href": "/cancellations"}, {"label": "Trust & safety", "href": "/trust-safety"}}},
				{"title": "Legal", "links": []map[string]string{{"label": "Privacy policy", "href": "/privacy"}, {"label": "Terms of service", "href": "/terms"}, {"label": "Cookie policy", "href": "/cookies"}, {"label": "Accessibility", "href": "/accessibility"}}},
				{"title": "Account", "links": []map[string]string{{"label": "Log in", "href": "/login"}, {"label": "Register", "href": "/register"}, {"label": "Profile", "href": "/profile"}}},
			},
			"ru": []map[string]any{
				{"title": "Навигация", "links": []map[string]string{{"label": "Главная", "href": "/"}, {"label": "Направления", "href": "/destinations"}, {"label": "Журнал", "href": "/journal"}}},
				{"title": "Компания", "links": []map[string]string{{"label": "О нас", "href": "/about"}, {"label": "Контакты", "href": "/contact"}}},
				{"title": "Поддержка", "links": []map[string]string{{"label": "Центр помощи", "href": "/help"}, {"label": "Условия отмены", "href": "/cancellations"}, {"label": "Доверие и безопасность", "href": "/trust-safety"}}},
				{"title": "Правовая информация", "links": []map[string]string{{"label": "Политика конфиденциальности", "href": "/privacy"}, {"label": "Условия использования", "href": "/terms"}, {"label": "Политика cookie", "href": "/cookies"}, {"label": "Доступность", "href": "/accessibility"}}},
				{"title": "Аккаунт", "links": []map[string]string{{"label": "Войти", "href": "/login"}, {"label": "Регистрация", "href": "/register"}, {"label": "Профиль", "href": "/profile"}}},
			},
			"lv": []map[string]any{
				{"title": "Pārlūkot", "links": []map[string]string{{"label": "Sākums", "href": "/"}, {"label": "Galamērķi", "href": "/destinations"}, {"label": "Žurnāls", "href": "/journal"}}},
				{"title": "Uzņēmums", "links": []map[string]string{{"label": "Par mums", "href": "/about"}, {"label": "Kontakti", "href": "/contact"}}},
				{"title": "Atbalsts", "links": []map[string]string{{"label": "Palīdzības centrs", "href": "/help"}, {"label": "Atcelšanas nosacījumi", "href": "/cancellations"}, {"label": "Uzticamība un drošība", "href": "/trust-safety"}}},
				{"title": "Juridiskā informācija", "links": []map[string]string{{"label": "Privātuma politika", "href": "/privacy"}, {"label": "Pakalpojumu noteikumi", "href": "/terms"}, {"label": "Sīkfailu politika", "href": "/cookies"}, {"label": "Piekļūstamība", "href": "/accessibility"}}},
				{"title": "Konts", "links": []map[string]string{{"label": "Pieteikties", "href": "/login"}, {"label": "Reģistrēties", "href": "/register"}, {"label": "Profils", "href": "/profile"}}},
			},
		}),

		cb("profile", "eyebrow", map[string]any{"en": "Account", "ru": "Аккаунт", "lv": "Konts"}),
		cb("profile", "title", map[string]any{"en": "Your profile", "ru": "Ваш профиль", "lv": "Jūsu profils"}),
		cb("profile", "photoTitle", map[string]any{"en": "Photo", "ru": "Фото", "lv": "Foto"}),
		cb("profile", "photoHint", map[string]any{"en": "JPG, PNG, WEBP or GIF, up to 5MB.", "ru": "JPG, PNG, WEBP или GIF, до 5 МБ.", "lv": "JPG, PNG, WEBP vai GIF, līdz 5 MB."}),
		cb("profile", "changePhoto", map[string]any{"en": "Change photo", "ru": "Изменить фото", "lv": "Mainīt foto"}),
		cb("profile", "removePhoto", map[string]any{"en": "Remove", "ru": "Удалить", "lv": "Noņemt"}),
		cb("profile", "photoUpdated", map[string]any{"en": "Photo updated", "ru": "Фото обновлено", "lv": "Foto atjaunināts"}),
		cb("profile", "photoRemoved", map[string]any{"en": "Photo removed", "ru": "Фото удалено", "lv": "Foto noņemts"}),
		cb("profile", "photoUploadError", map[string]any{"en": "Could not upload photo", "ru": "Не удалось загрузить фото", "lv": "Neizdevās augšupielādēt foto"}),
		cb("profile", "photoRemoveError", map[string]any{"en": "Could not remove photo", "ru": "Не удалось удалить фото", "lv": "Neizdevās noņemt foto"}),
		cb("profile", "passwordTitle", map[string]any{"en": "Password", "ru": "Пароль", "lv": "Parole"}),
		cb("profile", "currentPasswordLabel", map[string]any{"en": "Current password", "ru": "Текущий пароль", "lv": "Pašreizējā parole"}),
		cb("profile", "newPasswordLabel", map[string]any{"en": "New password", "ru": "Новый пароль", "lv": "Jaunā parole"}),
		cb("profile", "confirmPasswordLabel", map[string]any{"en": "Confirm new password", "ru": "Подтвердите новый пароль", "lv": "Apstipriniet jauno paroli"}),
		cb("profile", "errCurrentPasswordRequired", map[string]any{"en": "Enter your current password", "ru": "Введите текущий пароль", "lv": "Ievadiet pašreizējo paroli"}),
		cb("profile", "errNewPasswordShort", map[string]any{"en": "At least 8 characters", "ru": "Не менее 8 символов", "lv": "Vismaz 8 rakstzīmes"}),
		cb("profile", "errNewPasswordLong", map[string]any{"en": "At most 72 characters", "ru": "Не более 72 символов", "lv": "Ne vairāk kā 72 rakstzīmes"}),
		cb("profile", "errPasswordMismatch", map[string]any{"en": "Passwords don't match", "ru": "Пароли не совпадают", "lv": "Paroles nesakrīt"}),
		cb("profile", "updatePassword", map[string]any{"en": "Update password", "ru": "Обновить пароль", "lv": "Atjaunināt paroli"}),
		cb("profile", "updatingPassword", map[string]any{"en": "Updating…", "ru": "Обновление…", "lv": "Atjaunina…"}),
		cb("profile", "passwordUpdated", map[string]any{"en": "Password updated", "ru": "Пароль обновлён", "lv": "Parole atjaunināta"}),
		cb("profile", "passwordUpdateError", map[string]any{"en": "Could not update password", "ru": "Не удалось обновить пароль", "lv": "Neizdevās atjaunināt paroli"}),
		cb("profile", "signOutEverywhereButton", map[string]any{"en": "Sign out of all devices", "ru": "Выйти на всех устройствах", "lv": "Izrakstīties no visām ierīcēm"}),
		cb("profile", "signingOutEverywhere", map[string]any{"en": "Signing out…", "ru": "Выход…", "lv": "Izraksta…"}),
		cb("profile", "signOutEverywhereHint", map[string]any{"en": "Ends every signed-in session, including this one.", "ru": "Завершает все активные сеансы, включая текущий.", "lv": "Pārtrauc visas pieteiktās sesijas, ieskaitot šo."}),
		cb("profile", "signOutEverywhereSuccess", map[string]any{"en": "Signed out of all devices", "ru": "Выполнен выход на всех устройствах", "lv": "Izrakstīšanās no visām ierīcēm veiksmīga"}),
		cb("profile", "signOutEverywhereError", map[string]any{"en": "Could not sign out of all devices", "ru": "Не удалось выйти на всех устройствах", "lv": "Neizdevās izrakstīties no visām ierīcēm"}),
		cb("profile", "wishlistTitle", map[string]any{"en": "Wishlist", "ru": "Избранное", "lv": "Vēlmju saraksts"}),
		cb("profile", "wishlistEmpty", map[string]any{"en": "Nothing saved yet. Tap the heart on any tour to add it here.", "ru": "Пока ничего не сохранено. Нажмите на сердечко у любого тура, чтобы добавить его сюда.", "lv": "Vēl nekas nav saglabāts. Pieskarieties sirsniņai pie jebkuras tūres, lai pievienotu to šeit."}),
		cb("profile", "wishlistEmptyCta", map[string]any{"en": "Browse tours", "ru": "Смотреть туры", "lv": "Pārlūkot tūres"}),
		cb("profile", "tripsTitle", map[string]any{"en": "Tours you've been on", "ru": "Туры, в которых вы побывали", "lv": "Tūres, kurās esat bijis"}),
		cb("profile", "tripsEmpty", map[string]any{"en": "No trips on record yet.", "ru": "Пока нет поездок в истории.", "lv": "Vēl nav reģistrētu ceļojumu."}),
		cb("profile", "tripsEmptyCta", map[string]any{"en": "Explore destinations", "ru": "Смотреть направления", "lv": "Pārlūkot galamērķus"}),
		cb("profile", "visitedOn", map[string]any{"en": "Visited {date}", "ru": "Посещено {date}", "lv": "Apmeklēts {date}"}),
		cb("profile", "wishlistSave", map[string]any{"en": "Save to wishlist", "ru": "Добавить в избранное", "lv": "Saglabāt vēlmju sarakstā"}),
		cb("profile", "wishlistRemove", map[string]any{"en": "Remove from wishlist", "ru": "Удалить из избранного", "lv": "Noņemt no vēlmju saraksta"}),
		cb("profile", "bookingsTitle", map[string]any{"en": "Your bookings", "ru": "Ваши бронирования", "lv": "Jūsu rezervācijas"}),
		cb("profile", "bookingsEmpty", map[string]any{"en": "No trips booked yet. Reserve a spot and it'll show up here.", "ru": "Пока нет забронированных поездок. Забронируйте место, и оно появится здесь.", "lv": "Vēl nav rezervētu ceļojumu. Rezervējiet vietu, un tā parādīsies šeit."}),
		cb("profile", "bookingsEmptyCta", map[string]any{"en": "Find a trip", "ru": "Найти поездку", "lv": "Atrast ceļojumu"}),
		cb("profile", "bookingDeparts", map[string]any{"en": "Departs {date}", "ru": "Отправление {date}", "lv": "Izbraukšana {date}"}),
		cb("profile", "bookingTravelers", map[string]any{
			"en": "{count, plural, one {# traveler} other {# travelers}}",
			"ru": "{count, plural, one {# путешественник} few {# путешественника} many {# путешественников} other {# путешественников}}",
			"lv": "{count, plural, zero {# ceļotāju} one {# ceļotājs} other {# ceļotāji}}",
		}),
		cb("profile", "bookingTotal", map[string]any{"en": "{total} total", "ru": "Итого {total}", "lv": "Kopā {total}"}),
		cb("profile", "bookingStatusPending", map[string]any{"en": "Pending", "ru": "В ожидании", "lv": "Gaida"}),
		cb("profile", "bookingStatusConfirmed", map[string]any{"en": "Confirmed", "ru": "Подтверждено", "lv": "Apstiprināts"}),
		cb("profile", "bookingStatusCancelled", map[string]any{"en": "Cancelled", "ru": "Отменено", "lv": "Atcelts"}),
		cb("profile", "bookingCancel", map[string]any{"en": "Cancel booking", "ru": "Отменить бронирование", "lv": "Atcelt rezervāciju"}),
		cb("profile", "bookingCancelConfirm", map[string]any{"en": "Confirm cancel", "ru": "Подтвердить отмену", "lv": "Apstiprināt atcelšanu"}),
		cb("profile", "bookingCancelKeep", map[string]any{"en": "Keep it", "ru": "Оставить", "lv": "Paturēt"}),
		cb("profile", "bookingCancelled", map[string]any{"en": "Booking cancelled", "ru": "Бронирование отменено", "lv": "Rezervācija atcelta"}),
		cb("profile", "bookingCancelError", map[string]any{"en": "Could not cancel your booking", "ru": "Не удалось отменить бронирование", "lv": "Neizdevās atcelt rezervāciju"}),
	}

	return db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "namespace"}, {Name: "key"}},
		DoUpdates: clause.AssignmentColumns([]string{"value", "updated_at"}),
	}).Create(&blocks).Error
}
