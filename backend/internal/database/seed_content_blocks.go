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
			"en": "Farhaven: find tours and experiences, book on Viator",
			"ru": "Farhaven: туры и экскурсии, бронирование на Viator",
			"lv": "Farhaven: tūres un pieredzes, rezervēšana Viator",
		}),
		cb("seo", "siteDescription", map[string]any{
			"en": "An independent guide to tours and experiences from Viator. Browse by destination, then book on Viator. Farhaven sells nothing and takes no payments.",
			"ru": "Независимый путеводитель по турам и экскурсиям Viator. Выбирайте по направлениям и бронируйте на Viator. Farhaven ничего не продаёт и не принимает платежи.",
			"lv": "Neatkarīgs ceļvedis pa Viator tūrēm un pieredzēm. Izvēlieties pēc galamērķa un rezervējiet Viator. Farhaven neko nepārdod un nepieņem maksājumus.",
		}),
		// Per-route <title> + meta description. Dynamic routes (tour, journal
		// post) build these from their own content instead.
		cb("seo", "home", map[string]any{
			"en": map[string]string{
				"title":       "Farhaven: find tours and experiences, book on Viator",
				"description": "Browse tours and experiences by destination, with city guides and places to stay. Booking and payment happen on Viator.",
			},
			"ru": map[string]string{
				"title":       "Farhaven: туры и экскурсии, бронирование на Viator",
				"description": "Туры и экскурсии по направлениям, путеводители по городам и места для проживания. Бронирование и оплата происходят на Viator.",
			},
			"lv": map[string]string{
				"title":       "Farhaven: tūres un pieredzes, rezervēšana Viator",
				"description": "Tūres un pieredzes pēc galamērķa, pilsētu ceļveži un naktsmītnes. Rezervēšana un maksājums notiek Viator.",
			},
		}),
		cb("seo", "destinations", map[string]any{
			"en": map[string]string{
				"title":       "Tours & destinations",
				"description": "Browse tours from Viator by destination and category, from beach escapes to mountain treks and city breaks. Book on Viator.",
			},
			"ru": map[string]string{
				"title":       "Туры и направления",
				"description": "Туры Viator по направлениям и категориям: от пляжного отдыха до горных походов и городских поездок. Бронирование на Viator.",
			},
			"lv": map[string]string{
				"title":       "Tūres un galamērķi",
				"description": "Viator tūres pēc galamērķa un kategorijas, no pludmales atpūtas līdz kalnu pārgājieniem un pilsētu ceļojumiem. Rezervēšana Viator.",
			},
		}),
		cb("seo", "journal", map[string]any{
			"en": map[string]string{
				"title":       "Journal",
				"description": "Destination guides and travel notes from Farhaven.",
			},
			"ru": map[string]string{
				"title":       "Журнал",
				"description": "Путеводители по направлениям и заметки о путешествиях от Farhaven.",
			},
			"lv": map[string]string{
				"title":       "Žurnāls",
				"description": "Galamērķu ceļveži un ceļojumu piezīmes no Farhaven.",
			},
		}),
		cb("seo", "about", map[string]any{
			"en": map[string]string{
				"title":       "About Farhaven",
				"description": "Farhaven is an independent guide to tours from Viator. We sell nothing and take no payments; bookings happen on Viator.",
			},
			"ru": map[string]string{
				"title":       "О Farhaven",
				"description": "Farhaven - независимый путеводитель по турам Viator. Мы ничего не продаём и не принимаем платежи: бронирование на Viator.",
			},
			"lv": map[string]string{
				"title":       "Par Farhaven",
				"description": "Farhaven ir neatkarīgs ceļvedis pa Viator tūrēm. Mēs neko nepārdodam un nepieņemam maksājumus: rezervēšana notiek Viator.",
			},
		}),
		cb("seo", "contact", map[string]any{
			"en": map[string]string{
				"title":       "Contact",
				"description": "Send Farhaven a message about the site. For bookings, changes or refunds contact Viator.",
			},
			"ru": map[string]string{
				"title":       "Контакты",
				"description": "Напишите Farhaven о сайте. По вопросам бронирования, изменений и возвратов обращайтесь в Viator.",
			},
			"lv": map[string]string{
				"title":       "Kontakti",
				"description": "Uzrakstiet Farhaven par vietni. Par rezervācijām, izmaiņām un atmaksu sazinieties ar Viator.",
			},
		}),
		cb("seo", "help", map[string]any{
			"en": map[string]string{
				"title":       "Help center",
				"description": "Answers about booking on Viator, changes and cancellations, prices and what's included in a tour.",
			},
			"ru": map[string]string{
				"title":       "Центр помощи",
				"description": "Ответы о бронировании на Viator, изменениях и отмене, ценах и о том, что входит в тур.",
			},
			"lv": map[string]string{
				"title":       "Palīdzības centrs",
				"description": "Atbildes par rezervēšanu Viator, izmaiņām un atcelšanu, cenām un to, kas ietilpst tūrē.",
			},
		}),
		cb("seo", "cancellations", map[string]any{
			"en": map[string]string{
				"title":       "Cancellations & refunds",
				"description": "Farhaven takes no bookings or payments. Cancellations and refunds are handled by Viator and the tour operator.",
			},
			"ru": map[string]string{
				"title":       "Отмена и возврат",
				"description": "Farhaven не принимает бронирования и платежи. Отменой и возвратом занимаются Viator и организатор тура.",
			},
			"lv": map[string]string{
				"title":       "Atcelšana un atmaksa",
				"description": "Farhaven nepieņem rezervācijas un maksājumus. Atcelšanu un atmaksu kārto Viator un tūres organizators.",
			},
		}),
		cb("seo", "trust", map[string]any{
			"en": map[string]string{
				"title":       "How this site works",
				"description": "Farhaven is an independent information site: it sells no tours, takes no payments, and links to Viator to book.",
			},
			"ru": map[string]string{
				"title":       "Как работает сайт",
				"description": "Farhaven - независимый информационный сайт: не продаёт туры, не принимает платежи и ведёт на Viator для бронирования.",
			},
			"lv": map[string]string{
				"title":       "Kā darbojas vietne",
				"description": "Farhaven ir neatkarīga informatīva vietne: tā nepārdod tūres, nepieņem maksājumus un novirza uz Viator rezervēšanai.",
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
				"description": "What Farhaven collects, how it is used, who receives it and how to access or delete your data.",
			},
			"ru": map[string]string{
				"title":       "Политика конфиденциальности",
				"description": "Что собирает Farhaven, как это используется, кто получает данные и как получить доступ к данным или удалить их.",
			},
			"lv": map[string]string{
				"title":       "Privātuma politika",
				"description": "Ko Farhaven vāc, kā to izmanto, kas saņem datus un kā piekļūt datiem vai tos dzēst.",
			},
		}),
		cb("seo", "terms", map[string]any{
			"en": map[string]string{
				"title":       "Terms of service",
				"description": "The terms for using Farhaven: what the site is, that bookings and payments happen on Viator, affiliate links and liability.",
			},
			"ru": map[string]string{
				"title":       "Условия использования",
				"description": "Условия использования Farhaven: что это за сайт, бронирование и оплата на Viator, партнёрские ссылки и ответственность.",
			},
			"lv": map[string]string{
				"title":       "Pakalpojumu noteikumi",
				"description": "Farhaven lietošanas noteikumi: kas ir šī vietne, rezervēšana un maksājumi Viator, partneru saites un atbildība.",
			},
		}),
		cb("seo", "login", map[string]any{
			"en": map[string]string{
				"title":       "Log in",
				"description": "Log in to your Farhaven account to see the tours you saved.",
			},
			"ru": map[string]string{
				"title":       "Вход",
				"description": "Войдите в аккаунт Farhaven, чтобы увидеть сохранённые туры.",
			},
			"lv": map[string]string{
				"title":       "Pieteikties",
				"description": "Piesakieties Farhaven kontā, lai redzētu saglabātās tūres.",
			},
		}),
		cb("seo", "register", map[string]any{
			"en": map[string]string{
				"title":       "Create your account",
				"description": "Create a free Farhaven account to save tours to a wishlist.",
			},
			"ru": map[string]string{
				"title":       "Создайте аккаунт",
				"description": "Создайте бесплатный аккаунт Farhaven, чтобы сохранять туры в избранное.",
			},
			"lv": map[string]string{
				"title":       "Izveidojiet savu kontu",
				"description": "Izveidojiet bezmaksas Farhaven kontu, lai saglabātu tūres izlasē.",
			},
		}),
		cb("seo", "profile", map[string]any{
			"en": map[string]string{
				"title":       "Your profile",
				"description": "Manage your Farhaven account and saved tours.",
			},
			"ru": map[string]string{
				"title":       "Ваш профиль",
				"description": "Управляйте аккаунтом Farhaven и сохранёнными турами.",
			},
			"lv": map[string]string{
				"title":       "Jūsu profils",
				"description": "Pārvaldiet savu Farhaven kontu un saglabātās tūres.",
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
			"en": "An independent guide to tours and experiences from Viator.",
			"ru": "Независимый путеводитель по турам и экскурсиям Viator.",
			"lv": "Neatkarīgs ceļvedis pa Viator tūrēm un pieredzēm.",
		}),
		cb("footer", "disclosure", map[string]any{
			"en": "Farhaven is an independent website. We do not sell tours, take bookings or accept payments. Tours are sold and operated by third parties; when you choose Book on Viator you leave this site and book with Viator under its terms. Links to Viator contain our affiliate ID, and we may earn a commission at no extra cost to you.",
			"ru": "Farhaven - независимый сайт. Мы не продаём туры, не принимаем бронирования и платежи. Туры продают и проводят третьи стороны: нажимая «Забронировать на Viator», вы покидаете этот сайт и бронируете на Viator на условиях Viator. Ссылки на Viator содержат наш партнёрский идентификатор, и мы можем получить комиссию без дополнительных затрат для вас.",
			"lv": "Farhaven ir neatkarīga vietne. Mēs nepārdodam tūres, nepieņemam rezervācijas un maksājumus. Tūres pārdod un vada trešās puses: izvēloties “Rezervēt Viator”, jūs pametat šo vietni un rezervējat Viator saskaņā ar tā noteikumiem. Saites uz Viator satur mūsu partnera identifikatoru, un mēs varam saņemt komisiju bez papildu izmaksām jums.",
		}),
		cb("footer", "backToTop", map[string]any{"en": "Back to top", "ru": "Наверх", "lv": "Uz augšu"}),
		cb("footer", "copyright", map[string]any{
			"en": "© 2026 Farhaven",
			"ru": "© 2026 Farhaven",
			"lv": "© 2026 Farhaven",
		}),
		cb("footer", "legal", map[string]any{
			"en": []map[string]string{{"label": "Privacy", "href": "/privacy"}, {"label": "Terms", "href": "/terms"}, {"label": "Cookies", "href": "/cookies"}, {"label": "Sitemap", "href": "/sitemap"}},
			"ru": []map[string]string{{"label": "Конфиденциальность", "href": "/privacy"}, {"label": "Условия", "href": "/terms"}, {"label": "Cookie", "href": "/cookies"}, {"label": "Карта сайта", "href": "/sitemap"}},
			"lv": []map[string]string{{"label": "Privātums", "href": "/privacy"}, {"label": "Noteikumi", "href": "/terms"}, {"label": "Sīkfaili", "href": "/cookies"}, {"label": "Vietnes karte", "href": "/sitemap"}},
		}),

		cb("home", "heroTitle", map[string]any{"en": "Inspiration for future getaways", "ru": "Вдохновение для будущих поездок", "lv": "Iedvesma turpmākiem ceļojumiem"}),
		cb("home", "heroSubtitle", map[string]any{
			"en": "Tours and experiences from Viator, organised by destination. Find one you like and book it on Viator.",
			"ru": "Туры и экскурсии Viator по направлениям. Найдите подходящий и забронируйте его на Viator.",
			"lv": "Viator tūres un pieredzes pēc galamērķiem. Atrodiet piemērotāko un rezervējiet to Viator.",
		}),
		cb("home", "popularTours", map[string]any{"en": "Popular tours", "ru": "Популярные туры", "lv": "Populārākās tūres"}),
		cb("home", "popularDestinations", map[string]any{"en": "Popular destinations", "ru": "Популярные направления", "lv": "Populāri galamērķi"}),
		cb("home", "fromTheJournal", map[string]any{"en": "From the journal", "ru": "Из журнала", "lv": "No žurnāla"}),
		cb("home", "seeAll", map[string]any{"en": "See all", "ru": "Смотреть все", "lv": "Skatīt visu"}),
		cb("home", "weekendTrips", map[string]any{"en": "Weekend trips", "ru": "Поездки на выходные", "lv": "Nedēļas nogales ceļojumi"}),
		cb("home", "shortTripsTitle", map[string]any{"en": "Short trips near you", "ru": "Короткие поездки рядом с вами", "lv": "Īsi ceļojumi jūsu tuvumā"}),
		cb("home", "shortTripsSubtitle", map[string]any{
			"en": "Shorter tours you can find here and book on Viator. See what's close by.",
			"ru": "Короткие туры, которые можно найти здесь и забронировать на Viator. Посмотрите, что рядом.",
			"lv": "Īsākas tūres, ko var atrast šeit un rezervēt Viator. Skatiet, kas ir tuvumā.",
		}),
		cb("home", "whyTitle", map[string]any{
			"en": "How Farhaven helps",
			"ru": "Чем помогает Farhaven",
			"lv": "Kā palīdz Farhaven",
		}),
		cb("home", "whyPoints", map[string]any{
			"en": []map[string]string{
				{"title": "All in one place", "text": "Tours and experiences from Viator, sorted by destination and category."},
				{"title": "Ratings from Viator", "text": "Ratings and review counts are Viator's, from travelers who booked there."},
				{"title": "City context", "text": "Short city guides and places to stay next to each tour."},
				{"title": "Booking stays on Viator", "text": "We don't sell tours or take payments. You book and pay on Viator."},
			},
			"ru": []map[string]string{
				{"title": "Всё в одном месте", "text": "Туры и экскурсии Viator, разложенные по направлениям и категориям."},
				{"title": "Рейтинги Viator", "text": "Рейтинги и число отзывов принадлежат Viator, их оставили путешественники, бронировавшие там."},
				{"title": "Контекст города", "text": "Краткие путеводители по городам и места для проживания рядом с каждым туром."},
				{"title": "Бронирование на Viator", "text": "Мы не продаём туры и не принимаем платежи. Вы бронируете и платите на Viator."},
			},
			"lv": []map[string]string{
				{"title": "Viss vienuviet", "text": "Viator tūres un pieredzes, sakārtotas pēc galamērķiem un kategorijām."},
				{"title": "Viator vērtējumi", "text": "Vērtējumi un atsauksmju skaits pieder Viator, tos atstājuši ceļotāji, kas tur rezervējuši."},
				{"title": "Pilsētas konteksts", "text": "Īsi pilsētu ceļveži un naktsmītnes pie katras tūres."},
				{"title": "Rezervēšana Viator", "text": "Mēs nepārdodam tūres un nepieņemam maksājumus. Jūs rezervējat un maksājat Viator."},
			},
		}),
		cb("home", "ctaTitle", map[string]any{
			"en": "Find your next trip",
			"ru": "Найдите следующую поездку",
			"lv": "Atrodiet nākamo ceļojumu",
		}),
		cb("home", "ctaSubtitle", map[string]any{"en": "Browse the full catalogue and find the trip that fits.", "ru": "Просмотрите весь каталог и найдите подходящую поездку.", "lv": "Pārlūkojiet visu katalogu un atrodiet piemērotu ceļojumu."}),
		cb("home", "ctaButton", map[string]any{"en": "Find your tour", "ru": "Найти тур", "lv": "Atrast tūri"}),
		cb("home", "mapPrompt", map[string]any{"en": "Allow location access to see trips near you", "ru": "Разрешите доступ к геолокации, чтобы увидеть поездки рядом с вами", "lv": "Atļaujiet piekļuvi atrašanās vietai, lai redzētu ceļojumus jūsu tuvumā"}),
		cb("home", "mapEnable", map[string]any{"en": "Enable location", "ru": "Включить геолокацию", "lv": "Iespējot atrašanās vietu"}),
		cb("home", "mapUnavailable", map[string]any{"en": "Location unavailable, showing Lisbon", "ru": "Геолокация недоступна, показан Лиссабон", "lv": "Atrašanās vieta nav pieejama, rāda Lisabonu"}),
		cb("home", "trustTitle", map[string]any{"en": "Farhaven by the numbers", "ru": "Farhaven в цифрах", "lv": "Farhaven skaitļos"}),
		cb("home", "trustStats", map[string]any{
			"en": []map[string]string{
				{"value": "150+", "label": "Tours listed"},
				{"value": "24", "label": "Destinations"},
				{"value": "24", "label": "Countries"},
				{"value": "3", "label": "Site languages"},
			},
			"ru": []map[string]string{
				{"value": "150+", "label": "Туров в каталоге"},
				{"value": "24", "label": "Направления"},
				{"value": "24", "label": "Страны"},
				{"value": "3", "label": "Языка сайта"},
			},
			"lv": []map[string]string{
				{"value": "150+", "label": "Tūres katalogā"},
				{"value": "24", "label": "Galamērķi"},
				{"value": "24", "label": "Valstis"},
				{"value": "3", "label": "Vietnes valodas"},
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
		cb("tour", "leaveReview", map[string]any{"en": "Leave a review", "ru": "Оставить отзыв", "lv": "Atstāt atsauksmi"}),
		cb("tour", "leaveReviewNote", map[string]any{"en": "You need an account to leave a review, and can post one per trip.", "ru": "Чтобы оставить отзыв, нужен аккаунт, на одну поездку можно оставить один отзыв.", "lv": "Lai atstātu atsauksmi, nepieciešams konts, un par katru ceļojumu var atstāt vienu atsauksmi."}),
		cb("tour", "perPerson", map[string]any{"en": "/ person", "ru": "/ чел.", "lv": "/ personai"}),
		cb("tour", "priceFrom", map[string]any{
			"en": "From",
			"ru": "от",
			"lv": "no",
		}),
		cb("tour", "bookOnViator", map[string]any{
			"en": "Book on Viator",
			"ru": "Забронировать на Viator",
			"lv": "Rezervēt Viator",
		}),
		cb("tour", "viatorNotice", map[string]any{
			"en": "You'll be taken to Viator to choose a date and pay. Farhaven does not sell tours or take payments, and may earn a commission if you book.",
			"ru": "Вы перейдёте на Viator, чтобы выбрать дату и оплатить. Farhaven не продаёт туры, не принимает платежи и может получить комиссию, если вы забронируете.",
			"lv": "Jūs tiksiet pārvirzīts uz Viator, lai izvēlētos datumu un samaksātu. Farhaven nepārdod tūres, nepieņem maksājumus un var saņemt komisiju, ja rezervējat.",
		}),
		cb("tour", "priceNote", map[string]any{
			"en": "Indicative price from Viator, refreshed only periodically. Other currencies are converted for reference. The price on Viator applies.",
			"ru": "Ориентировочная цена Viator, обновляется лишь периодически. Другие валюты пересчитаны для справки. Действует цена на Viator.",
			"lv": "Orientējoša Viator cena, tiek atjaunota tikai periodiski. Citas valūtas pārrēķinātas informācijai. Ir spēkā cena Viator.",
		}),
		cb("tour", "wikipediaLicense", map[string]any{
			"en": "Text from Wikipedia, licensed <license>CC BY-SA 4.0</license>. Photos come from Wikimedia Commons, each under its own licence (see the article).",
			"ru": "Текст из Википедии, лицензия <license>CC BY-SA 4.0</license>. Фотографии из Wikimedia Commons, у каждой своя лицензия (см. статью).",
			"lv": "Teksts no Vikipēdijas, licence <license>CC BY-SA 4.0</license>. Fotogrāfijas no Wikimedia Commons, katrai sava licence (skatiet rakstu).",
		}),
		cb("tour", "bookingUnavailable", map[string]any{
			"en": "The booking link for this tour is not available right now.",
			"ru": "Ссылка для бронирования этого тура сейчас недоступна.",
			"lv": "Šīs tūres rezervēšanas saite pašlaik nav pieejama.",
		}),
		cb("tour", "hotelsNote", map[string]any{
			"en": "Hotels near this destination, for reference. Farhaven does not sell rooms; links open the hotel's own site or Booking.com.",
			"ru": "Отели рядом с этим направлением, для справки. Farhaven не продаёт номера: ссылки ведут на сайт отеля или Booking.com.",
			"lv": "Viesnīcas šī galamērķa tuvumā, informācijai. Farhaven nepārdod numurus: saites ved uz viesnīcas vietni vai Booking.com.",
		}),
		cb("tour", "questions", map[string]any{
			"en": "Spotted a mistake on this page?",
			"ru": "Заметили ошибку на этой странице?",
			"lv": "Pamanījāt kļūdu šajā lapā?",
		}),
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
		cb("forms", "registerDoneBody", map[string]any{
			"en": "Your account is ready, {email}. Save tours you like with the heart icon.",
			"ru": "Ваш аккаунт готов, {email}. Сохраняйте понравившиеся туры значком сердца.",
			"lv": "Jūsu konts ir gatavs, {email}. Saglabājiet tūres, kas patīk, ar sirds ikonu.",
		}),
		cb("forms", "nameLabel", map[string]any{"en": "Full name", "ru": "Полное имя", "lv": "Pilns vārds"}),
		cb("forms", "namePlaceholder", map[string]any{"en": "Jamie Rivera", "ru": "Jamie Rivera", "lv": "Jamie Rivera"}),
		cb("forms", "registerPasswordPlaceholder", map[string]any{"en": "At least 8 characters", "ru": "Не менее 8 символов", "lv": "Vismaz 8 rakstzīmes"}),
		cb("forms", "emailNote", map[string]any{
			"en": "We'll only use your email for your account and the messages you ask for.",
			"ru": "Мы используем вашу почту только для аккаунта и сообщений, о которых вы просите.",
			"lv": "Mēs izmantosim jūsu e-pastu tikai kontam un ziņojumiem, ko jūs pieprasāt.",
		}),
		cb("forms", "registerConsent", map[string]any{
			"en": "By creating an account or continuing with Google you accept the <terms>Terms</terms> and confirm you have read the <privacy>Privacy policy</privacy>. You must be at least 16.",
			"ru": "Создавая аккаунт или входя через Google, вы принимаете <terms>Условия использования</terms> и подтверждаете, что прочитали <privacy>Политику конфиденциальности</privacy>. Вам должно быть не менее 16 лет.",
			"lv": "Izveidojot kontu vai turpinot ar Google, jūs pieņemat <terms>Noteikumus</terms> un apliecināt, ka esat izlasījis <privacy>Privātuma politiku</privacy>. Jums jābūt vismaz 16 gadus vecam.",
		}),
		cb("forms", "contactConsent", map[string]any{
			"en": "We use your name, email and message only to reply. See the <privacy>Privacy policy</privacy>.",
			"ru": "Мы используем имя, почту и сообщение только чтобы ответить. См. <privacy>Политику конфиденциальности</privacy>.",
			"lv": "Mēs izmantojam jūsu vārdu, e-pastu un ziņu tikai, lai atbildētu. Skatiet <privacy>Privātuma politiku</privacy>.",
		}),
		cb("forms", "haveAccount", map[string]any{"en": "Already have an account?", "ru": "Уже есть аккаунт?", "lv": "Jau ir konts?"}),
		cb("forms", "logInLink", map[string]any{"en": "Log in", "ru": "Войти", "lv": "Pieteikties"}),
		cb("forms", "contactNameLabel", map[string]any{"en": "Name", "ru": "Имя", "lv": "Vārds"}),
		cb("forms", "contactNamePlaceholder", map[string]any{"en": "Your name", "ru": "Ваше имя", "lv": "Jūsu vārds"}),
		cb("forms", "errNameRequiredShort", map[string]any{"en": "Enter your name", "ru": "Введите имя", "lv": "Ievadiet vārdu"}),
		cb("forms", "contactEmailPlaceholder", map[string]any{"en": "you@example.com", "ru": "you@example.com", "lv": "you@example.com"}),
		cb("forms", "messageLabel", map[string]any{"en": "Message", "ru": "Сообщение", "lv": "Ziņojums"}),
		cb("forms", "messagePlaceholder", map[string]any{"en": "How can we help?", "ru": "Чем можем помочь?", "lv": "Kā mēs varam palīdzēt?"}),
		cb("forms", "sending", map[string]any{"en": "Sending…", "ru": "Отправка…", "lv": "Sūta…"}),
		cb("forms", "sendMessage", map[string]any{"en": "Send message", "ru": "Отправить сообщение", "lv": "Sūtīt ziņojumu"}),
		cb("forms", "contactDoneTitle", map[string]any{"en": "Message sent", "ru": "Сообщение отправлено", "lv": "Ziņojums nosūtīts"}),
		cb("forms", "contactDoneBody", map[string]any{
			"en": "We'll reply as soon as we can.",
			"ru": "Мы ответим, как только сможем.",
			"lv": "Mēs atbildēsim, cik ātri vien varēsim.",
		}),
		cb("forms", "honeypotLabel", map[string]any{"en": "Leave this field empty", "ru": "Оставьте это поле пустым", "lv": "Atstājiet šo lauku tukšu"}),
		cb("forms", "continueWithGoogle", map[string]any{"en": "Continue with Google", "ru": "Продолжить через Google", "lv": "Turpināt ar Google"}),
		cb("forms", "googleDemoToast", map[string]any{"en": "Google sign-in isn't available in this demo yet.", "ru": "Вход через Google пока недоступен в этой демоверсии.", "lv": "Google pieteikšanās šajā demoversijā vēl nav pieejama."}),
		cb("forms", "tabRegister", map[string]any{"en": "Create account", "ru": "Создать аккаунт", "lv": "Izveidot kontu"}),
		cb("forms", "tabLogin", map[string]any{"en": "Log in", "ru": "Войти", "lv": "Pieteikties"}),
		cb("forms", "captionRegister", map[string]any{
			"en": "Your account keeps the tours you save in one place.",
			"ru": "Ваш аккаунт хранит сохранённые туры в одном месте.",
			"lv": "Jūsu konts glabā saglabātās tūres vienuviet.",
		}),
		cb("forms", "captionLogin", map[string]any{
			"en": "Welcome back. Your saved tours are right where you left them.",
			"ru": "С возвращением. Сохранённые туры там, где вы их оставили.",
			"lv": "Laipni atpakaļ. Jūsu saglabātās tūres ir tur, kur tās atstājāt.",
		}),
		cb("forms", "authHeadline1", map[string]any{"en": "Blurred world,", "ru": "Размытый мир,", "lv": "Izplūdusi pasaule,"}),
		cb("forms", "authHeadline2", map[string]any{"en": "clear plan.", "ru": "чёткий план.", "lv": "skaidrs plāns."}),
		cb("forms", "authAlt", map[string]any{"en": "Traveler portrait", "ru": "Портрет путешественника", "lv": "Ceļotāja portrets"}),

		cb("destinations", "heading", map[string]any{"en": "Tours & destinations", "ru": "Туры и направления", "lv": "Tūres un galamērķi"}),
		cb("destinations", "subtitle", map[string]any{
			"en": "{count} tours from Viator",
			"ru": "{count} туров Viator",
			"lv": "{count} Viator tūres",
		}),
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
			"en": "An independent guide to tours from Viator.",
			"ru": "Независимый путеводитель по турам Viator.",
			"lv": "Neatkarīgs ceļvedis pa Viator tūrēm.",
		}),
		cb("about", "intro", map[string]any{
			"en": []string{
				"Farhaven is an independent website that helps you find tours and experiences around the world. We list tours from Viator by destination, add short city guides and places to stay, and link you to Viator to book.",
				"We do not organise or sell trips, take bookings or handle payments. If you book through our links, Viator may pay us a commission at no extra cost to you.",
			},
			"ru": []string{
				"Farhaven - независимый сайт, который помогает находить туры и экскурсии по всему миру. Мы собираем туры Viator по направлениям, добавляем краткие путеводители по городам и места для проживания и отправляем вас на Viator для бронирования.",
				"Мы не организуем и не продаём поездки, не принимаем бронирования и не работаем с платежами. Если вы бронируете по нашим ссылкам, Viator может выплатить нам комиссию без дополнительных затрат для вас.",
			},
			"lv": []string{
				"Farhaven ir neatkarīga vietne, kas palīdz atrast tūres un pieredzes visā pasaulē. Mēs apkopojam Viator tūres pēc galamērķiem, pievienojam īsus pilsētu ceļvežus un naktsmītnes un novirzām jūs uz Viator, lai rezervētu.",
				"Mēs neorganizējam un nepārdodam ceļojumus, nepieņemam rezervācijas un nestrādājam ar maksājumiem. Ja rezervējat, izmantojot mūsu saites, Viator var izmaksāt mums komisiju bez papildu izmaksām jums.",
			},
		}),
		cb("about", "stats", map[string]any{
			"en": []map[string]string{
				{"value": "150+", "label": "Tours listed"},
				{"value": "24", "label": "Destinations"},
				{"value": "3", "label": "Site languages"},
			},
			"ru": []map[string]string{
				{"value": "150+", "label": "Туров в каталоге"},
				{"value": "24", "label": "Направления"},
				{"value": "3", "label": "Языка сайта"},
			},
			"lv": []map[string]string{
				{"value": "150+", "label": "Tūres katalogā"},
				{"value": "24", "label": "Galamērķi"},
				{"value": "3", "label": "Vietnes valodas"},
			},
		}),
		cb("about", "values", map[string]any{
			"en": []map[string]string{
				{"title": "Independent", "text": "We don't run tours, so we have no reason to steer you towards our own."},
				{"title": "Transparent", "text": "Every booking happens on Viator, and we say so on every tour page."},
				{"title": "Useful context", "text": "City guides and places to stay next to each tour."},
			},
			"ru": []map[string]string{
				{"title": "Независимость", "text": "Мы не проводим туры, поэтому нам незачем продвигать собственные."},
				{"title": "Прозрачность", "text": "Каждое бронирование происходит на Viator, и мы говорим об этом на каждой странице тура."},
				{"title": "Полезный контекст", "text": "Путеводители по городам и места для проживания рядом с каждым туром."},
			},
			"lv": []map[string]string{
				{"title": "Neatkarība", "text": "Mēs nevadām tūres, tāpēc mums nav iemesla virzīt jūs uz savām."},
				{"title": "Caurspīdīgums", "text": "Katra rezervācija notiek Viator, un mēs to norādām katrā tūres lapā."},
				{"title": "Noderīgs konteksts", "text": "Pilsētu ceļveži un naktsmītnes pie katras tūres."},
			},
		}),

		cb("contact", "kicker", map[string]any{
			"en": "Questions · feedback",
			"ru": "Вопросы · отзывы",
			"lv": "Jautājumi · atsauksmes",
		}),
		cb("contact", "title", map[string]any{"en": "Contact us", "ru": "Свяжитесь с нами", "lv": "Sazinieties ar mums"}),
		cb("contact", "panelKicker", map[string]any{"en": "Get in touch", "ru": "Свяжитесь с нами", "lv": "Sazinieties"}),
		cb("contact", "panelTitle", map[string]any{
			"en": "Send us a message.",
			"ru": "Напишите нам.",
			"lv": "Uzrakstiet mums.",
		}),
		cb("contact", "photoAlt", map[string]any{"en": "Two travellers comparing notes", "ru": "Два путешественника сверяют заметки", "lv": "Divi ceļotāji salīdzina piezīmes"}),
		cb("contact", "details", map[string]any{
			"en": []map[string]string{
				{"label": "Bookings", "value": "Made and paid on Viator"},
				{"label": "Refunds", "value": "Handled by Viator"},
			},
			"ru": []map[string]string{
				{"label": "Бронирование", "value": "Оформляется и оплачивается на Viator"},
				{"label": "Возвраты", "value": "Через Viator"},
			},
			"lv": []map[string]string{
				{"label": "Rezervācijas", "value": "Tiek veiktas un apmaksātas Viator"},
				{"label": "Atmaksas", "value": "Caur Viator"},
			},
		}),
		// Each link carries its own href now (not just a label) - the previous
		// shape was a bare label string matched against a frontend English-only
		// LINK_HREFS map, which silently produced dead "#" links on ru/lv since
		// the label arriving at runtime was already localized. Fixed alongside
		// adding the Cookie policy link so it doesn't inherit the same bug.
		cb("footer", "columns", map[string]any{
			"en": []map[string]any{
				{
					"title": "About",
					"links": []map[string]string{
						{"href": "/about", "label": "About us"},
						{"href": "/journal", "label": "Journal"},
						{"href": "/contact", "label": "Contact"},
					},
				},
				{
					"title": "Support",
					"links": []map[string]string{
						{"href": "/help", "label": "Help center"},
						{"href": "/cancellations", "label": "Cancellations & refunds"},
						{"href": "/trust-safety", "label": "How this site works"},
					},
				},
				{
					"title": "Legal",
					"links": []map[string]string{
						{"href": "/privacy", "label": "Privacy policy"},
						{"href": "/terms", "label": "Terms of service"},
						{"href": "/cookies", "label": "Cookie policy"},
						{"href": "/accessibility", "label": "Accessibility"},
					},
				},
			},
			"ru": []map[string]any{
				{
					"title": "О сайте",
					"links": []map[string]string{
						{"href": "/about", "label": "О нас"},
						{"href": "/journal", "label": "Журнал"},
						{"href": "/contact", "label": "Контакты"},
					},
				},
				{
					"title": "Поддержка",
					"links": []map[string]string{
						{"href": "/help", "label": "Центр помощи"},
						{"href": "/cancellations", "label": "Отмена и возврат"},
						{"href": "/trust-safety", "label": "Как работает сайт"},
					},
				},
				{
					"title": "Правовая информация",
					"links": []map[string]string{
						{"href": "/privacy", "label": "Политика конфиденциальности"},
						{"href": "/terms", "label": "Условия использования"},
						{"href": "/cookies", "label": "Политика cookie"},
						{"href": "/accessibility", "label": "Доступность"},
					},
				},
			},
			"lv": []map[string]any{
				{
					"title": "Par vietni",
					"links": []map[string]string{
						{"href": "/about", "label": "Par mums"},
						{"href": "/journal", "label": "Žurnāls"},
						{"href": "/contact", "label": "Kontakti"},
					},
				},
				{
					"title": "Atbalsts",
					"links": []map[string]string{
						{"href": "/help", "label": "Palīdzības centrs"},
						{"href": "/cancellations", "label": "Atcelšana un atmaksa"},
						{"href": "/trust-safety", "label": "Kā darbojas vietne"},
					},
				},
				{
					"title": "Juridiskā informācija",
					"links": []map[string]string{
						{"href": "/privacy", "label": "Privātuma politika"},
						{"href": "/terms", "label": "Pakalpojumu noteikumi"},
						{"href": "/cookies", "label": "Sīkfailu politika"},
						{"href": "/accessibility", "label": "Piekļūstamība"},
					},
				},
			},
		}),

		cb("help", "title", map[string]any{"en": "Help center", "ru": "Центр помощи", "lv": "Palīdzības centrs"}),
		cb("help", "intro", map[string]any{
			"en": "Answers to the questions we hear most. Can't find yours? Use the contact form.",
			"ru": "Ответы на самые частые вопросы. Не нашли свой? Напишите через форму обратной связи.",
			"lv": "Atbildes uz biežākajiem jautājumiem. Neatradāt savējo? Rakstiet, izmantojot kontaktformu.",
		}),
		cb("help", "stuck", map[string]any{
			"en": "Still stuck? Send us a message and we'll reply when we can.",
			"ru": "Всё ещё нужна помощь? Напишите нам, мы ответим, как только сможем.",
			"lv": "Joprojām nepieciešama palīdzība? Uzrakstiet mums, mēs atbildēsim, cik ātri varēsim.",
		}),
		cb("help", "contactCta", map[string]any{"en": "Contact us", "ru": "Свяжитесь с нами", "lv": "Sazinieties ar mums"}),
		cb("help", "faqs", map[string]any{
			"en": []map[string]string{
				{"question": "How do I book a tour?", "answer": "Open a tour and choose Book on Viator. You'll be taken to Viator's page for that tour, where you pick a date and pay. Farhaven does not take bookings."},
				{"question": "Who runs the tours?", "answer": "Local operators listed on Viator. Farhaven does not organise, guide or sell any tour."},
				{"question": "How do I change or cancel a booking?", "answer": "Through Viator: use the link in your confirmation email or your Viator account. Farhaven can't change, cancel or refund bookings. See Cancellations & refunds."},
				{"question": "Are the prices final?", "answer": "Prices are shown as \"from\" prices and come from Viator. The price on Viator's page when you book is the one that counts."},
				{"question": "What's included in a tour?", "answer": "Each tour's Viator page lists what is included and excluded. We show a summary; Viator's page is the source."},
			},
			"ru": []map[string]string{
				{"question": "Как забронировать тур?", "answer": "Откройте тур и нажмите «Забронировать на Viator». Вы попадёте на страницу этого тура на Viator, где выбираете дату и оплачиваете. Farhaven не принимает бронирования."},
				{"question": "Кто проводит туры?", "answer": "Местные организаторы, представленные на Viator. Farhaven не организует, не ведёт и не продаёт туры."},
				{"question": "Как изменить или отменить бронирование?", "answer": "Через Viator: по ссылке из письма с подтверждением или в вашем аккаунте Viator. Farhaven не может изменять и отменять бронирования или возвращать деньги. См. «Отмена и возврат»."},
				{"question": "Цены окончательные?", "answer": "Показаны цены «от», они берутся у Viator. Верна цена на странице Viator в момент бронирования."},
				{"question": "Что входит в тур?", "answer": "На странице тура на Viator указано, что включено и что не включено. Мы показываем краткое описание, источник - страница Viator."},
			},
			"lv": []map[string]string{
				{"question": "Kā rezervēt tūri?", "answer": "Atveriet tūri un izvēlieties “Rezervēt Viator”. Jūs nonāksiet šīs tūres lapā Viator, kur izvēlaties datumu un maksājat. Farhaven nepieņem rezervācijas."},
				{"question": "Kas vada tūres?", "answer": "Vietējie organizatori, kas pārstāvēti Viator. Farhaven neorganizē, nevada un nepārdod tūres."},
				{"question": "Kā mainīt vai atcelt rezervāciju?", "answer": "Caur Viator: izmantojiet saiti apstiprinājuma e-pastā vai savā Viator kontā. Farhaven nevar mainīt vai atcelt rezervācijas, kā arī atmaksāt naudu. Skatiet sadaļu “Atcelšana un atmaksa”."},
				{"question": "Vai cenas ir galīgas?", "answer": "Tiek rādītas cenas “no”, tās nāk no Viator. Ir spēkā cena Viator lapā rezervēšanas brīdī."},
				{"question": "Kas ietilpst tūrē?", "answer": "Katras tūres Viator lapā norādīts, kas ir iekļauts un kas nav. Mēs rādām kopsavilkumu, avots ir Viator lapa."},
			},
		}),

		cb("cancellations", "title", map[string]any{
			"en": "Cancellations & refunds",
			"ru": "Отмена и возврат",
			"lv": "Atcelšana un atmaksa",
		}),
		cb("cancellations", "intro", map[string]any{
			"en": "Farhaven doesn't take bookings or payments, so it can't cancel, change or refund anything. Every booking is made on Viator, and Viator and the tour operator handle cancellations and refunds.",
			"ru": "Farhaven не принимает бронирования и платежи, поэтому не может ничего отменить, изменить или вернуть. Каждое бронирование делается на Viator, а отменами и возвратами занимаются Viator и организатор тура.",
			"lv": "Farhaven nepieņem rezervācijas un maksājumus, tāpēc nevar neko atcelt, mainīt vai atmaksāt. Katra rezervācija tiek veikta Viator, un atcelšanu un atmaksu kārto Viator un tūres organizators.",
		}),
		cb("cancellations", "reschedule", map[string]any{
			"en": "Farhaven can't move dates or issue refunds: we don't hold your booking or your money.",
			"ru": "Farhaven не может переносить даты или возвращать деньги: у нас нет ни вашего бронирования, ни ваших денег.",
			"lv": "Farhaven nevar pārcelt datumus vai atmaksāt naudu: mums nav ne jūsu rezervācijas, ne jūsu naudas.",
		}),
		cb("cancellations", "tiers", map[string]any{
			"en": []map[string]string{
				{"window": "Before you book", "refund": "Check the policy", "detail": "Each tour's cancellation policy is shown on its Viator page before you pay. Read it first."},
				{"window": "After you book", "refund": "Use Viator", "detail": "Cancel or change the booking through the link in your Viator confirmation email or your Viator account."},
				{"window": "If something goes wrong", "refund": "Contact Viator", "detail": "Complaints and refund requests go to Viator's customer support, not to Farhaven."},
			},
			"ru": []map[string]string{
				{"window": "Перед бронированием", "refund": "Проверьте условия", "detail": "Условия отмены каждого тура указаны на его странице Viator до оплаты. Прочитайте их заранее."},
				{"window": "После бронирования", "refund": "Через Viator", "detail": "Отмените или измените бронирование по ссылке из письма с подтверждением Viator или в своём аккаунте Viator."},
				{"window": "Если что-то пошло не так", "refund": "Обратитесь в Viator", "detail": "Жалобы и запросы на возврат направляйте в службу поддержки Viator, а не в Farhaven."},
			},
			"lv": []map[string]string{
				{"window": "Pirms rezervēšanas", "refund": "Pārbaudiet noteikumus", "detail": "Katras tūres atcelšanas noteikumi ir norādīti tās Viator lapā pirms maksājuma. Izlasiet tos iepriekš."},
				{"window": "Pēc rezervēšanas", "refund": "Caur Viator", "detail": "Atceliet vai mainiet rezervāciju, izmantojot saiti Viator apstiprinājuma e-pastā vai savā Viator kontā."},
				{"window": "Ja kaut kas noiet greizi", "refund": "Sazinieties ar Viator", "detail": "Sūdzības un atmaksas pieprasījumi jāsūta Viator klientu atbalstam, nevis Farhaven."},
			},
		}),

		cb("trust", "title", map[string]any{
			"en": "How this site works",
			"ru": "Как работает сайт",
			"lv": "Kā darbojas vietne",
		}),
		cb("trust", "intro", map[string]any{
			"en": "Farhaven is an independent information site. This is what that means for you.",
			"ru": "Farhaven - независимый информационный сайт. Вот что это значит для вас.",
			"lv": "Farhaven ir neatkarīga informatīva vietne. Lūk, ko tas nozīmē jums.",
		}),
		cb("trust", "pillars", map[string]any{
			"en": []map[string]string{
				{"title": "We don't sell tours", "text": "Tours are sold by Viator and run by local operators. Farhaven only lists them and links to Viator."},
				{"title": "Payments happen on Viator", "text": "We never see or store your payment details. You pay on Viator's own checkout."},
				{"title": "Ratings come from Viator", "text": "Ratings and review counts belong to Viator and its travelers. We don't write or edit reviews."},
				{"title": "We may earn a commission", "text": "If you book through our links, Viator may pay us a commission at no extra cost to you. It doesn't change prices or which tours we list."},
			},
			"ru": []map[string]string{
				{"title": "Мы не продаём туры", "text": "Туры продаёт Viator, а проводят местные организаторы. Farhaven лишь показывает их и ведёт на Viator."},
				{"title": "Оплата происходит на Viator", "text": "Мы не видим и не храним ваши платёжные данные. Вы платите на странице оформления заказа Viator."},
				{"title": "Рейтинги принадлежат Viator", "text": "Рейтинги и число отзывов принадлежат Viator и его путешественникам. Мы не пишем и не редактируем отзывы."},
				{"title": "Мы можем получать комиссию", "text": "Если вы бронируете по нашим ссылкам, Viator может выплатить нам комиссию без дополнительных затрат для вас. Это не влияет ни на цены, ни на то, какие туры мы показываем."},
			},
			"lv": []map[string]string{
				{"title": "Mēs nepārdodam tūres", "text": "Tūres pārdod Viator, un tās vada vietējie organizatori. Farhaven tikai parāda tās un novirza uz Viator."},
				{"title": "Maksājums notiek Viator", "text": "Mēs neredzam un neglabājam jūsu maksājuma datus. Jūs maksājat Viator norēķinu lapā."},
				{"title": "Vērtējumi nāk no Viator", "text": "Vērtējumi un atsauksmju skaits pieder Viator un tā ceļotājiem. Mēs neveidojam un nerediģējam atsauksmes."},
				{"title": "Mēs varam saņemt komisiju", "text": "Ja rezervējat, izmantojot mūsu saites, Viator var izmaksāt mums komisiju bez papildu izmaksām jums. Tas neietekmē cenas vai to, kuras tūres mēs rādām."},
			},
		}),

		cb("sitemap", "title", map[string]any{"en": "Sitemap", "ru": "Карта сайта", "lv": "Vietnes karte"}),
		cb("sitemap", "intro", map[string]any{"en": "Every page on Farhaven, in one place.", "ru": "Все страницы Farhaven в одном месте.", "lv": "Visas Farhaven lapas vienuviet."}),

		cb("accessibility", "title", map[string]any{"en": "Accessibility", "ru": "Доступность", "lv": "Piekļūstamība"}),
		cb("accessibility", "p1", map[string]any{
			"en": "We want everyone to be able to browse tours and read the journal on this site, regardless of ability. We work toward conformance with WCAG 2.1 level AA across our pages: keyboard navigation, sufficient color contrast, and screen-reader-friendly markup.",
			"ru": "Мы хотим, чтобы каждый мог просматривать туры и читать журнал на этом сайте независимо от возможностей. Мы стремимся к соответствию WCAG 2.1 уровня AA на всех страницах: навигация с клавиатуры, достаточный цветовой контраст и разметка, удобная для программ экранного доступа.",
			"lv": "Mēs vēlamies, lai ikviens varētu pārlūkot tūres un lasīt žurnālu šajā vietnē neatkarīgi no spējām. Mēs strādājam pie atbilstības WCAG 2.1 AA līmenim visās lapās: navigācija ar tastatūru, pietiekams krāsu kontrasts un ekrāna lasītājiem draudzīga marķēšana.",
		}),
		cb("accessibility", "p2", map[string]any{"en": "This is an ongoing effort. If you run into a page or feature that isn't accessible to you, we want to know so we can fix it.", "ru": "Это постоянная работа. Если вы столкнулись со страницей или функцией, недоступной для вас, сообщите нам, мы это исправим.", "lv": "Šis ir nepārtraukts process. Ja saskaraties ar lapu vai funkciju, kas jums nav pieejama, mēs vēlamies par to zināt, lai to labotu."}),
		cb("accessibility", "p3", map[string]any{
			"en": "Send us a message through the contact form with the page and a description of the issue, and we'll get back to you.",
			"ru": "Напишите нам через форму обратной связи, указав страницу и описание проблемы, и мы вернёмся к вам.",
			"lv": "Uzrakstiet mums, izmantojot kontaktformu, norādot lapu un problēmas aprakstu, un mēs jums atbildēsim.",
		}),

		cb("notFound", "label", map[string]any{"en": "404", "ru": "404", "lv": "404"}),
		cb("notFound", "title", map[string]any{"en": "Lost your way?", "ru": "Заблудились?", "lv": "Apmaldījāties?"}),
		cb("notFound", "body", map[string]any{"en": "This page wandered off the map. Head back and pick up the trail.", "ru": "Эта страница ушла с карты. Вернитесь назад и продолжите путь.", "lv": "Šī lapa ir pazudusi no kartes. Dodieties atpakaļ un turpiniet ceļu."}),
		cb("notFound", "cta", map[string]any{"en": "Back home", "ru": "На главную", "lv": "Atpakaļ uz sākumu"}),

		cb("legal", "privacyTitle", map[string]any{"en": "Privacy policy", "ru": "Политика конфиденциальности", "lv": "Privātuma politika"}),
		cb("legal", "privacyUpdated", map[string]any{
			"en": "Last updated September 2026.",
			"ru": "Последнее обновление: сентябрь 2026 г.",
			"lv": "Pēdējoreiz atjaunināts 2026. gada septembrī.",
		}),
		cb("legal", "termsTitle", map[string]any{"en": "Terms of service", "ru": "Условия использования", "lv": "Pakalpojumu noteikumi"}),
		cb("legal", "termsUpdated", map[string]any{
			"en": "Last updated September 2026.",
			"ru": "Последнее обновление: сентябрь 2026 г.",
			"lv": "Pēdējoreiz atjaunināts 2026. gada septembrī.",
		}),
		cb("legal", "privacySections", map[string]any{
			"en": []map[string]string{
				{"title": "What we collect", "text": "If you create an account: your name, email address and password (stored hashed), or, if you use Google sign-in, your name, email and Google account ID. We also store your wishlist and, if you use it, the messages you send through the contact form. We process technical data such as your IP address, browser and the pages you view to run and secure the site."},
				{"title": "How we use it", "text": "To run your account and wishlist, answer your messages, keep the site secure and, only with your consent, understand which pages are useful. We don't sell your data."},
				{"title": "Legal bases", "text": "We process account data to provide the account you asked for, messages to answer you, and security data (IP address, logs) for our legitimate interest in keeping the site working and secure. Analytics and any non-essential cookies are used only with your consent, which you can withdraw at any time."},
				{"title": "Who receives it", "text": "Service providers that help run the site: our hosting provider, Cloudflare (Turnstile, the anti-bot check on our sign-up and contact forms), Google (sign-in if you choose it, and Analytics only if you consent) and CookieYes (the cookie banner). Your browser also loads some content directly from third parties, which receive your IP address and browser details when a page uses them: map tiles from OpenStreetMap, city photos from Wikimedia, tour photos from Viator's image servers (operated by Tripadvisor) and, only when you use the Google sign-in button, Google's sign-in script. When you choose Book on Viator you go to Viator's website, which has its own privacy policy and sets its own cookies, including affiliate tracking. We do not send Viator your account details; the link only carries our affiliate identifiers so a booking can be credited to us."},
				{"title": "International transfers", "text": "Google, Cloudflare and CookieYes may process data outside the EU/EEA, including in the United States, under the safeguards they provide, such as standard contractual clauses or the EU-US Data Privacy Framework."},
				{"title": "How long we keep it", "text": "We keep your account data for as long as your account exists. Contact messages are kept until you ask us to remove them. Nightly database backups are kept for 14 days, so removed data disappears from them within that time."},
				{"title": "Your rights", "text": "You can ask us for a copy of your data, to correct or delete it, to limit or object to its processing, or withdraw consent at any time (for analytics, in the cookie banner). Use the contact form on the Contact page. You can also complain to your national data protection authority."},
				{"title": "Children", "text": "The site is not meant for people under 16 and we do not knowingly collect their data."},
				{"title": "Who is responsible", "text": "The controller of your data is the operator of this website, reachable through the contact form on the Contact page."},
				{"title": "Cookies", "text": "We use essential cookies to keep you signed in and, only if you accept them in the cookie banner, Google Analytics cookies to understand which pages are useful. Google receives that usage data. See the cookie policy for details. You can disable non-essential cookies in your browser at any time."},
			},
			"ru": []map[string]string{
				{"title": "Что мы собираем", "text": "Если вы создаёте аккаунт: имя, адрес электронной почты и пароль (хранится в виде хеша) или, при входе через Google, имя, электронную почту и идентификатор аккаунта Google. Мы также храним ваше избранное и, если вы ею пользуетесь, сообщения, отправленные через форму обратной связи. Мы обрабатываем технические данные, такие как IP-адрес, браузер и просмотренные страницы, чтобы сайт работал и был защищён."},
				{"title": "Как мы это используем", "text": "Чтобы работали ваш аккаунт и избранное, отвечать на ваши сообщения, обеспечивать безопасность сайта и, только с вашего согласия, понимать, какие страницы полезны. Мы не продаём ваши данные."},
				{"title": "Правовые основания", "text": "Мы обрабатываем данные аккаунта, чтобы предоставить запрошенный вами аккаунт, сообщения - чтобы ответить вам, а данные безопасности (IP-адрес, журналы) - в наших законных интересах поддерживать работу и защиту сайта. Аналитика и необязательные cookie используются только с вашего согласия, которое можно отозвать в любой момент."},
				{"title": "Кто получает данные", "text": "Поставщики услуг, которые помогают работать сайту: наш хостинг-провайдер, Cloudflare (Turnstile, защита от ботов в формах регистрации и обратной связи), Google (вход, если вы его выбираете, и Analytics только с вашего согласия) и CookieYes (баннер cookie). Ваш браузер также загружает часть содержимого напрямую у третьих сторон, которые получают ваш IP-адрес и данные браузера, когда страница это использует: плитки карты от OpenStreetMap, фотографии городов из Wikimedia, фотографии туров с серверов изображений Viator (их обслуживает Tripadvisor) и, только когда вы используете кнопку входа через Google, скрипт входа Google. Когда вы нажимаете «Забронировать на Viator», вы переходите на сайт Viator, у которого своя политика конфиденциальности и свои cookie, включая партнёрское отслеживание. Мы не передаём Viator данные вашего аккаунта: ссылка содержит только наши партнёрские идентификаторы, чтобы бронирование можно было засчитать нам."},
				{"title": "Передача данных за границу", "text": "Google, Cloudflare и CookieYes могут обрабатывать данные за пределами ЕС и ЕЭЗ, в том числе в США, с применением предусмотренных ими гарантий, например стандартных договорных положений или Рамочной программы защиты данных ЕС-США."},
				{"title": "Как долго мы храним данные", "text": "Мы храним данные аккаунта, пока он существует. Сообщения из формы обратной связи хранятся, пока вы не попросите их удалить. Ночные резервные копии базы хранятся 14 дней, поэтому удалённые данные исчезают из них в течение этого срока."},
				{"title": "Ваши права", "text": "Вы можете запросить копию своих данных, их исправление или удаление, ограничение или возражение против обработки, а также в любой момент отозвать согласие (для аналитики это делается в баннере cookie). Напишите нам через форму обратной связи на странице «Контакты». Вы также можете подать жалобу в национальный орган по защите данных."},
				{"title": "Дети", "text": "Сайт не предназначен для лиц младше 16 лет, и мы сознательно не собираем их данные."},
				{"title": "Кто отвечает за данные", "text": "Оператор ваших данных - владелец этого сайта, с ним можно связаться через форму обратной связи на странице «Контакты»."},
				{"title": "Файлы cookie", "text": "Мы используем обязательные файлы cookie, чтобы сохранять вход в аккаунт, и, только если вы примете их в баннере cookie, аналитические cookie Google Analytics, чтобы понимать, какие страницы полезны. Эти данные об использовании получает Google. Подробности в политике использования cookie. Вы можете в любой момент отключить необязательные cookie в браузере."},
			},
			"lv": []map[string]string{
				{"title": "Ko mēs vācam", "text": "Ja izveidojat kontu: vārdu, e-pasta adresi un paroli (glabājas kā jaucējkods) vai, ja izmantojat Google pieteikšanos, vārdu, e-pastu un Google konta ID. Mēs glabājam arī jūsu izlasi un, ja to izmantojat, ziņojumus, ko sūtāt caur kontaktformu. Mēs apstrādājam tehniskos datus, piemēram, IP adresi, pārlūku un skatītās lapas, lai vietne darbotos un būtu droša."},
				{"title": "Kā mēs to izmantojam", "text": "Lai darbotos jūsu konts un izlase, lai atbildētu uz jūsu ziņojumiem, nodrošinātu vietnes drošību un, tikai ar jūsu piekrišanu, saprastu, kuras lapas ir noderīgas. Mēs nepārdodam jūsu datus."},
				{"title": "Juridiskais pamats", "text": "Mēs apstrādājam konta datus, lai nodrošinātu jūsu pieprasīto kontu, ziņojumus, lai jums atbildētu, un drošības datus (IP adrese, žurnāli) savās leģitīmajās interesēs uzturēt vietni darbībā un drošībā. Analītika un neobligātās sīkdatnes tiek izmantotas tikai ar jūsu piekrišanu, ko varat atsaukt jebkurā laikā."},
				{"title": "Kas saņem datus", "text": "Pakalpojumu sniedzēji, kas palīdz vietnei darboties: mūsu hostinga sniedzējs, Cloudflare (Turnstile, robotu pārbaude reģistrācijas un kontakta formās), Google (pieteikšanās, ja to izvēlaties, un Analytics tikai ar jūsu piekrišanu) un CookieYes (sīkdatņu baneris). Jūsu pārlūks arī ielādē daļu satura tieši no trešajām pusēm, kas saņem jūsu IP adresi un pārlūka datus, kad lapa to izmanto: kartes flīzes no OpenStreetMap, pilsētu fotogrāfijas no Wikimedia, tūru fotogrāfijas no Viator attēlu serveriem (tos apkalpo Tripadvisor) un, tikai lietojot Google pieteikšanās pogu, Google pieteikšanās skripts. Kad izvēlaties “Rezervēt Viator”, jūs nonākat Viator vietnē, kurai ir sava privātuma politika un savas sīkdatnes, ieskaitot partneru izsekošanu. Mēs nenododam Viator jūsu konta datus: saite satur tikai mūsu partnera identifikatorus, lai rezervāciju varētu ieskaitīt mums."},
				{"title": "Starptautiskā datu nosūtīšana", "text": "Google, Cloudflare un CookieYes var apstrādāt datus ārpus ES/EEZ, tostarp ASV, ievērojot to nodrošinātās garantijas, piemēram, standarta līguma klauzulas vai ES un ASV datu privātuma regulējumu."},
				{"title": "Cik ilgi mēs glabājam datus", "text": "Konta datus glabājam, kamēr konts pastāv. Kontaktformas ziņojumus glabājam, līdz lūdzat tos dzēst. Nakts datubāzes rezerves kopijas tiek glabātas 14 dienas, tāpēc dzēstie dati no tām pazūd šajā laikā."},
				{"title": "Jūsu tiesības", "text": "Jūs varat pieprasīt savu datu kopiju, to labošanu vai dzēšanu, apstrādes ierobežošanu vai iebilst pret to, kā arī jebkurā laikā atsaukt piekrišanu (analītikai to dara sīkdatņu baneri). Rakstiet mums, izmantojot kontaktformu lapā “Kontakti”. Varat arī iesniegt sūdzību savā valsts datu aizsardzības iestādē."},
				{"title": "Bērni", "text": "Vietne nav paredzēta personām, kas jaunākas par 16 gadiem, un mēs apzināti nevācam viņu datus."},
				{"title": "Kas atbild par datiem", "text": "Jūsu datu pārzinis ir šīs vietnes operators, ar kuru var sazināties, izmantojot kontaktformu lapā “Kontakti”."},
				{"title": "Sīkfaili", "text": "Mēs izmantojam nepieciešamos sīkfailus, lai jūs paliktu pieteicies, un tikai tad, ja tos pieņemat sīkfailu baneri, Google Analytics sīkfailus, lai saprastu, kuras lapas ir noderīgas. Šos lietošanas datus saņem Google. Sīkāku informāciju skatiet sīkfailu politikā. Jūs jebkurā laikā varat atspējot nebūtiskos sīkfailus savā pārlūkā."},
			},
		}),
		cb("legal", "termsSections", map[string]any{
			"en": []map[string]string{
				{"text": "Farhaven is an independent information website that lists tours and experiences and links to Viator, where they can be booked. Farhaven is not a travel agency, tour operator or seller of travel services, and it does not organise, sell or run any tour.", "title": "About this site"},
				{"text": "Choosing Book on Viator takes you to Viator's website. The booking, the payment, the confirmation and any refund are between you and Viator and the tour operator, under Viator's terms. Farhaven never receives your payment or card details and is not a party to that contract.", "title": "Bookings and payments"},
				{"text": "Links to Viator contain our affiliate identifiers. If you book, Viator may pay us a commission at no extra cost to you. This does not change the price you pay or which tours we list.", "title": "Affiliate links"},
				{"text": "Prices, durations, photos, descriptions and ratings come from Viator and are shown for information only. They are refreshed only periodically and can change or be out of date. Prices in other currencies are converted with reference exchange rates and are only indicative. The price and availability on Viator's page when you book are the ones that apply.", "title": "Prices, availability and content"},
				{"text": "Cancellations, changes and refunds are handled by Viator and the tour operator under the policy shown on Viator before you pay. Farhaven cannot cancel, change or refund a booking.", "title": "Cancellations and refunds"},
				{"text": "You can create an account to save tours to a wishlist. Keep your login details secure, give accurate information, and do not misuse the site, for example by scraping it, overloading it or trying to break into it. You must be at least 16 to create an account.", "title": "Your account"},
				{"text": "Hotels, maps, city descriptions and links come from third parties such as Booking.com and Wikipedia. Those sites are outside our control and have their own terms.", "title": "Third-party content and links"},
				{"text": "The site is provided as it is. To the extent the law allows, Farhaven is not liable for the tours, the operators, Viator or other third-party sites, or for decisions you make based on what is shown here. Nothing in these terms limits liability that cannot be limited by law.", "title": "Liability"},
				{"text": "We may update these terms from time to time. The version shown here, with the date above, is the one that applies.", "title": "Changes to these terms"},
			},
			"ru": []map[string]string{
				{"text": "Farhaven - независимый информационный сайт, который показывает туры и экскурсии и ведёт на Viator, где их можно забронировать. Farhaven не является турагентством, туроператором или продавцом туристических услуг и не организует, не продаёт и не проводит никакие туры.", "title": "О сайте"},
				{"text": "Кнопка «Забронировать на Viator» ведёт на сайт Viator. Бронирование, оплата, подтверждение и любые возвраты - это отношения между вами, Viator и организатором тура на условиях Viator. Farhaven никогда не получает ваш платёж или данные карты и не является стороной этого договора.", "title": "Бронирование и оплата"},
				{"text": "Ссылки на Viator содержат наши партнёрские идентификаторы. Если вы забронируете тур, Viator может выплатить нам комиссию без дополнительных затрат для вас. Это не меняет цену, которую вы платите, и не влияет на то, какие туры мы показываем.", "title": "Партнёрские ссылки"},
				{"text": "Цены, длительность, фотографии, описания и рейтинги берутся у Viator и показываются только для информации. Они обновляются лишь периодически и могут измениться или устареть. Цены в других валютах пересчитываются по справочным курсам и носят ориентировочный характер. Действуют цена и наличие мест на странице Viator в момент бронирования.", "title": "Цены, наличие мест и содержимое"},
				{"text": "Отменой, изменениями и возвратами занимаются Viator и организатор тура по правилам, указанным на Viator до оплаты. Farhaven не может отменить или изменить бронирование, а также вернуть деньги.", "title": "Отмена и возврат"},
				{"text": "Вы можете создать аккаунт, чтобы сохранять туры в избранное. Храните данные для входа в безопасности, указывайте достоверную информацию и не злоупотребляйте сайтом: например, не парсите его, не перегружайте и не пытайтесь взломать. Чтобы создать аккаунт, вам должно быть не менее 16 лет.", "title": "Ваш аккаунт"},
				{"text": "Отели, карты, описания городов и ссылки берутся у третьих сторон, например Booking.com и Википедии. Эти сайты нам неподконтрольны и имеют собственные условия.", "title": "Материалы и ссылки третьих сторон"},
				{"text": "Сайт предоставляется «как есть». В пределах, разрешённых законом, Farhaven не отвечает за туры, организаторов, Viator и другие сторонние сайты, а также за решения, принятые на основе показанной здесь информации. Ничто в этих условиях не ограничивает ответственность, которую нельзя ограничить по закону.", "title": "Ответственность"},
				{"text": "Мы можем время от времени обновлять эти условия. Действует версия, показанная здесь, с датой вверху страницы.", "title": "Изменения условий"},
			},
			"lv": []map[string]string{
				{"text": "Farhaven ir neatkarīga informatīva vietne, kas parāda tūres un pieredzes un novirza uz Viator, kur tās var rezervēt. Farhaven nav tūrisma aģentūra, tūroperators vai tūrisma pakalpojumu pārdevējs, un tā neorganizē, nepārdod un nevada nevienu tūri.", "title": "Par šo vietni"},
				{"text": "Izvēloties “Rezervēt Viator”, jūs nonākat Viator vietnē. Rezervācija, maksājums, apstiprinājums un jebkāda atmaksa ir attiecības starp jums, Viator un tūres organizatoru saskaņā ar Viator noteikumiem. Farhaven nekad nesaņem jūsu maksājumu vai kartes datus un nav šī līguma puse.", "title": "Rezervācijas un maksājumi"},
				{"text": "Saites uz Viator satur mūsu partnera identifikatorus. Ja rezervējat, Viator var izmaksāt mums komisiju bez papildu izmaksām jums. Tas nemaina cenu, ko maksājat, un neietekmē to, kuras tūres mēs rādām.", "title": "Partneru saites"},
				{"text": "Cenas, ilgums, fotogrāfijas, apraksti un vērtējumi nāk no Viator un tiek rādīti tikai informācijai. Tie tiek atjaunoti tikai periodiski un var mainīties vai novecot. Cenas citās valūtās tiek pārrēķinātas pēc atsauces kursiem un ir tikai orientējošas. Ir spēkā cena un pieejamība Viator lapā rezervēšanas brīdī.", "title": "Cenas, pieejamība un saturs"},
				{"text": "Atcelšanu, izmaiņas un atmaksu kārto Viator un tūres organizators saskaņā ar noteikumiem, kas norādīti Viator pirms maksājuma. Farhaven nevar atcelt vai mainīt rezervāciju, kā arī atmaksāt naudu.", "title": "Atcelšana un atmaksa"},
				{"text": "Varat izveidot kontu, lai saglabātu tūres izlasē. Glabājiet pieteikšanās datus drošībā, norādiet patiesu informāciju un nelietojiet vietni ļaunprātīgi, piemēram, neskrāpējiet to, nepārslogojiet un nemēģiniet uzlauzt. Lai izveidotu kontu, jums jābūt vismaz 16 gadus vecam.", "title": "Jūsu konts"},
				{"text": "Viesnīcas, kartes, pilsētu apraksti un saites nāk no trešajām pusēm, piemēram, Booking.com un Vikipēdijas. Šīs vietnes ir ārpus mūsu kontroles un tām ir savi noteikumi.", "title": "Trešo pušu saturs un saites"},
				{"text": "Vietne tiek sniegta “tāda, kāda tā ir”. Likuma pieļautajā apmērā Farhaven nav atbildīga par tūrēm, organizatoriem, Viator vai citām trešo pušu vietnēm, kā arī par lēmumiem, ko pieņemat, balstoties uz šeit rādīto informāciju. Nekas šajos noteikumos neierobežo atbildību, ko nevar ierobežot ar likumu.", "title": "Atbildība"},
				{"text": "Mēs varam laiku pa laikam atjaunināt šos noteikumus. Ir spēkā šeit redzamā versija ar datumu lapas augšdaļā.", "title": "Noteikumu izmaiņas"},
			},
		}),
		cb("legal", "cookiesTitle", map[string]any{"en": "Cookie policy", "ru": "Политика использования cookie", "lv": "Sīkfailu politika"}),
		cb("legal", "cookiesUpdated", map[string]any{"en": "Last updated September 2026.", "ru": "Последнее обновление: сентябрь 2026 г.", "lv": "Pēdējoreiz atjaunināts 2026. gada septembrī."}),
		cb("legal", "cookieSettingsButton", map[string]any{"en": "Manage cookie preferences", "ru": "Управлять настройками cookie", "lv": "Pārvaldīt sīkfailu iestatījumus"}),
		cb("legal", "cookiesSections", map[string]any{
			"en": []map[string]string{
				{"text": "Cookies and similar technologies (like your browser's local storage) that Farhaven or the services we embed may set when you visit.", "title": "What this covers"},
				{"text": "Keep you signed in, remember your session, carry security tokens, and remember your light/dark theme. Stored in your browser's local storage rather than a cookie. The sign-up, contact and newsletter forms also run Cloudflare Turnstile, an anti-bot check that keeps them safe; it loads only when you submit one of them. The site can't function without these, so they aren't part of the consent choice below.", "title": "Strictly necessary"},
				{"text": "Remembers your chosen display currency in a cookie. Rejecting it just means we fall back to USD and ask again next visit. It also remembers your chosen language in a cookie called NEXT_LOCALE.", "title": "Functional"},
				{"text": "With your consent we use Google Analytics to count visits and see which pages are useful. It sets the cookies _ga and _ga_GR9V9F04KL (kept up to two years) and sends page views plus basic device and browser data to Google. Nothing loads until you accept the Analytics category in the banner, and rejecting it or withdrawing later stops it. We don't run advertising or third-party advertising cookies.", "title": "Analytics & advertising"},
				{"title": "Third-party sites", "text": "When you choose Book on Viator, Viator's own website sets cookies (including affiliate tracking that credits a booking to us) under its own policy. Farhaven has no control over them. Maps, photos and the Google sign-in button also load from third parties, see the privacy policy."},
				{"text": "We use CookieYes, a third-party consent management platform, to show the banner on first visit and record your choice (it sets its own cookie to remember that record). Use the button below to reopen it and change your choice at any time. Rejecting Functional doesn't affect the strictly necessary items above. You can also block or delete cookies and local storage in your browser's own settings.", "title": "Your choice"},
				{"text": "We may update this page as the site's use of cookies changes; the version in effect when you last gave consent is the one that applied to that consent.", "title": "Changes to this policy"},
			},
			"ru": []map[string]string{
				{"text": "Файлы cookie и похожие технологии (например, локальное хранилище браузера), которые Farhaven или встроенные сервисы могут использовать при посещении сайта.", "title": "Что описывает эта страница"},
				{"text": "Сохраняют вход в аккаунт, сессию, токены безопасности и вашу светлую/тёмную тему. Хранятся в локальном хранилище браузера, а не в cookie. Формы регистрации, обратной связи и подписки также запускают Cloudflare Turnstile, проверку от ботов, которая их защищает; он загружается только при отправке одной из этих форм. Без них сайт не может работать, поэтому они не входят в выбор согласия ниже.", "title": "Строго необходимые"},
				{"text": "Запоминают выбранную вами валюту отображения в cookie-файле. Отказ от них означает, что мы вернёмся к USD и спросим снова при следующем визите. Также в cookie NEXT_LOCALE запоминается выбранный вами язык.", "title": "Функциональные"},
				{"text": "С вашего согласия мы используем Google Analytics, чтобы считать визиты и понимать, какие страницы полезны. Он устанавливает cookie _ga и _ga_GR9V9F04KL (хранятся до двух лет) и передаёт Google данные о просмотрах страниц, а также базовые данные об устройстве и браузере. Пока вы не примете категорию «Аналитика» в баннере, ничего не загружается, а отказ или последующий отзыв согласия останавливает сбор. Рекламных и сторонних рекламных cookie мы не используем.", "title": "Аналитика и реклама"},
				{"title": "Сторонние сайты", "text": "Когда вы нажимаете «Забронировать на Viator», сайт Viator устанавливает свои cookie (включая партнёрское отслеживание, которое засчитывает бронирование нам) по собственной политике. Farhaven не контролирует их. Карты, фотографии и кнопка входа через Google также загружаются у третьих сторон, см. политику конфиденциальности."},
				{"text": "Мы используем CookieYes, стороннюю платформу управления согласием, чтобы показывать баннер при первом посещении и записывать ваш выбор (она устанавливает собственный cookie для хранения этой записи). Используйте кнопку ниже, чтобы открыть его снова и изменить выбор в любой момент. Отказ от функциональных cookie не влияет на строго необходимые пункты выше. Вы также можете заблокировать или удалить cookie и локальное хранилище в настройках браузера.", "title": "Ваш выбор"},
				{"text": "Мы можем обновлять эту страницу по мере изменения использования cookie на сайте; версия, действовавшая на момент вашего последнего согласия, применяется к этому согласию.", "title": "Изменения этой политики"},
			},
			"lv": []map[string]string{
				{"text": "Sīkfailus un līdzīgas tehnoloģijas (piemēram, jūsu pārlūka lokālo krātuvi), ko Farhaven vai iegultie pakalpojumi var iestatīt, kad apmeklējat vietni.", "title": "Ko aptver šī lapa"},
				{"text": "Notur jūs pieteiktu, atceras jūsu sesiju, pārnēsā drošības marķierus un atceras jūsu gaišo/tumšo tēmu. Tiek glabāti pārlūka lokālajā krātuvē, nevis sīkfailā. Reģistrācijas, saziņas un abonēšanas veidlapas palaiž arī Cloudflare Turnstile, robotu pārbaudi, kas tās aizsargā; tā tiek ielādēta tikai, iesniedzot kādu no šīm veidlapām. Bez tiem vietne nevar darboties, tāpēc tie nav iekļauti tālāk esošajā piekrišanas izvēlē.", "title": "Obligāti nepieciešamie"},
				{"text": "Sīkfailā atceras jūsu izvēlēto attēlošanas valūtu. Noraidot to, mēs vienkārši atgriežamies pie USD un jautāsim vēlreiz nākamajā apmeklējumā. Sīkdatnē NEXT_LOCALE tiek saglabāta arī jūsu izvēlētā valoda.", "title": "Funkcionālie"},
				{"text": "Ar jūsu piekrišanu mēs izmantojam Google Analytics, lai skaitītu apmeklējumus un saprastu, kuras lapas ir noderīgas. Tas iestata sīkfailus _ga un _ga_GR9V9F04KL (glabājas līdz diviem gadiem) un sūta Google lapu skatījumus, kā arī pamata ierīces un pārlūka datus. Kamēr baneri nepieņemat kategoriju «Analītika», nekas netiek ielādēts, un noraidīšana vai vēlāka piekrišanas atsaukšana to aptur. Mēs neizmantojam reklāmas vai trešo pušu reklāmas sīkfailus.", "title": "Analītika un reklāma"},
				{"title": "Trešo pušu vietnes", "text": "Kad izvēlaties “Rezervēt Viator”, pati Viator vietne iestata savas sīkdatnes (ieskaitot partneru izsekošanu, kas rezervāciju ieskaita mums) saskaņā ar savu politiku. Farhaven tās nekontrolē. Kartes, fotogrāfijas un Google pieteikšanās poga arī tiek ielādētas no trešajām pusēm, skatiet privātuma politiku."},
				{"text": "Mēs izmantojam CookieYes, trešās puses piekrišanas pārvaldības platformu, lai pirmajā apmeklējumā parādītu baneri un ierakstītu jūsu izvēli (tā iestata savu sīkfailu, lai atcerētos šo ierakstu). Izmantojiet zemāk esošo pogu, lai to atkārtoti atvērtu un jebkurā laikā mainītu savu izvēli. Funkcionālo sīkfailu noraidīšana neietekmē iepriekš minētos obligāti nepieciešamos elementus. Sīkfailus un lokālo krātuvi varat arī bloķēt vai dzēst pārlūka iestatījumos.", "title": "Jūsu izvēle"},
				{"text": "Mēs varam atjaunināt šo lapu, mainoties vietnes sīkfailu izmantošanai; jūsu pēdējās piekrišanas brīdī spēkā esošā versija attiecas uz šo piekrišanu.", "title": "Šīs politikas izmaiņas"},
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
				{
					"title": "Explore",
					"links": []map[string]string{
						{"href": "/", "label": "Home"},
						{"href": "/destinations", "label": "Destinations"},
						{"href": "/journal", "label": "Journal"},
					},
				},
				{
					"title": "About",
					"links": []map[string]string{
						{"href": "/about", "label": "About us"},
						{"href": "/contact", "label": "Contact"},
					},
				},
				{
					"title": "Support",
					"links": []map[string]string{
						{"href": "/help", "label": "Help center"},
						{"href": "/cancellations", "label": "Cancellations & refunds"},
						{"href": "/trust-safety", "label": "How this site works"},
					},
				},
				{
					"title": "Legal",
					"links": []map[string]string{
						{"href": "/privacy", "label": "Privacy policy"},
						{"href": "/terms", "label": "Terms of service"},
						{"href": "/cookies", "label": "Cookie policy"},
						{"href": "/accessibility", "label": "Accessibility"},
					},
				},
				{
					"title": "Account",
					"links": []map[string]string{
						{"href": "/login", "label": "Log in"},
						{"href": "/register", "label": "Register"},
						{"href": "/profile", "label": "Profile"},
					},
				},
			},
			"ru": []map[string]any{
				{
					"title": "Навигация",
					"links": []map[string]string{
						{"href": "/", "label": "Главная"},
						{"href": "/destinations", "label": "Направления"},
						{"href": "/journal", "label": "Журнал"},
					},
				},
				{
					"title": "О сайте",
					"links": []map[string]string{
						{"href": "/about", "label": "О нас"},
						{"href": "/contact", "label": "Контакты"},
					},
				},
				{
					"title": "Поддержка",
					"links": []map[string]string{
						{"href": "/help", "label": "Центр помощи"},
						{"href": "/cancellations", "label": "Отмена и возврат"},
						{"href": "/trust-safety", "label": "Как работает сайт"},
					},
				},
				{
					"title": "Правовая информация",
					"links": []map[string]string{
						{"href": "/privacy", "label": "Политика конфиденциальности"},
						{"href": "/terms", "label": "Условия использования"},
						{"href": "/cookies", "label": "Политика cookie"},
						{"href": "/accessibility", "label": "Доступность"},
					},
				},
				{
					"title": "Аккаунт",
					"links": []map[string]string{
						{"href": "/login", "label": "Войти"},
						{"href": "/register", "label": "Регистрация"},
						{"href": "/profile", "label": "Профиль"},
					},
				},
			},
			"lv": []map[string]any{
				{
					"title": "Pārlūkot",
					"links": []map[string]string{
						{"href": "/", "label": "Sākums"},
						{"href": "/destinations", "label": "Galamērķi"},
						{"href": "/journal", "label": "Žurnāls"},
					},
				},
				{
					"title": "Par vietni",
					"links": []map[string]string{
						{"href": "/about", "label": "Par mums"},
						{"href": "/contact", "label": "Kontakti"},
					},
				},
				{
					"title": "Atbalsts",
					"links": []map[string]string{
						{"href": "/help", "label": "Palīdzības centrs"},
						{"href": "/cancellations", "label": "Atcelšana un atmaksa"},
						{"href": "/trust-safety", "label": "Kā darbojas vietne"},
					},
				},
				{
					"title": "Juridiskā informācija",
					"links": []map[string]string{
						{"href": "/privacy", "label": "Privātuma politika"},
						{"href": "/terms", "label": "Pakalpojumu noteikumi"},
						{"href": "/cookies", "label": "Sīkfailu politika"},
						{"href": "/accessibility", "label": "Piekļūstamība"},
					},
				},
				{
					"title": "Konts",
					"links": []map[string]string{
						{"href": "/login", "label": "Pieteikties"},
						{"href": "/register", "label": "Reģistrēties"},
						{"href": "/profile", "label": "Profils"},
					},
				},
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
		cb("profile", "wishlistSave", map[string]any{"en": "Save to wishlist", "ru": "Добавить в избранное", "lv": "Saglabāt vēlmju sarakstā"}),
		cb("profile", "wishlistRemove", map[string]any{"en": "Remove from wishlist", "ru": "Удалить из избранного", "lv": "Noņemt no vēlmju saraksta"}),
	}

	if err := db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "namespace"}, {Name: "key"}},
		DoUpdates: clause.AssignmentColumns([]string{"value", "updated_at"}),
	}).Create(&blocks).Error; err != nil {
		return err
	}
	// Upserting never removes rows, so copy the site no longer carries would
	// keep being served by /messages until it is deleted here.
	for _, k := range obsoleteBlocks {
		if err := db.Where(map[string]any{"namespace": k[0], "key": k[1]}).Delete(&models.ContentBlock{}).Error; err != nil {
			return err
		}
	}
	return nil
}

// obsoleteBlocks are keys removed when Farhaven stopped presenting itself as a
// seller: the internal booking flow, the fake testimonials and company stats,
// and the "free cancellation / pay later" promises.
var obsoleteBlocks = [][2]string{
	{"home", "newExperiences"}, {"home", "newBadge"}, {"home", "testimonialsTitle"}, {"home", "testimonials"},
	{"forms", "bookingInterest"}, {"forms", "change"},
	{"tour", "reserve"}, {"tour", "notChargedYet"}, {"tour", "freeCancellation"}, {"tour", "payLater"},
	{"tour", "bookingConfirmedTitle"}, {"tour", "bookingConfirmedBody"}, {"tour", "bookingConfirmedTotal"},
	{"tour", "bookingError"}, {"tour", "startDateLabel"}, {"tour", "travelersLabel"},
	{"tour", "factCancellation"}, {"tour", "valCancellation"}, {"tour", "factLanguages"}, {"tour", "valLanguages"},
	{"tour", "verifiedOnly"},
	{"profile", "bookingCancel"}, {"profile", "bookingCancelConfirm"}, {"profile", "bookingCancelError"},
	{"profile", "bookingCancelKeep"}, {"profile", "bookingCancelled"}, {"profile", "bookingDeparts"},
	{"profile", "bookingStatusCancelled"}, {"profile", "bookingStatusConfirmed"}, {"profile", "bookingStatusPending"},
	{"profile", "bookingTotal"}, {"profile", "bookingTravelers"}, {"profile", "bookingsEmpty"},
	{"footer", "newsletterTitle"}, {"footer", "newsletterSubtitle"}, {"footer", "newsletterPlaceholder"}, {"footer", "newsletterButton"}, {"footer", "newsletterSending"}, {"footer", "newsletterDone"}, {"footer", "newsletterError"}, {"footer", "newsletterHoneypotLabel"},
	{"profile", "bookingsEmptyCta"}, {"profile", "bookingsTitle"},
	{"profile", "tripsEmpty"}, {"profile", "tripsEmptyCta"}, {"profile", "tripsTitle"}, {"profile", "visitedOn"},
}
