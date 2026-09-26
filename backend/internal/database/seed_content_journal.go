package database

import (
	"time"

	"github.com/technovizor/travel-agency/internal/models"
	"gorm.io/gorm"
)

type journalContent struct {
	slug      string
	en        map[string]any
	ru        map[string]any
	lv        map[string]any
	published time.Time
}

func jdate(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

var journalSeed = []journalContent{
	{
		slug:      "best-time-to-visit-the-greek-islands",
		published: jdate(2026, time.August, 12),
		en: map[string]any{
			"title":   "Best time to visit the Greek islands",
			"excerpt": "Shoulder-season crowds are thinner and the light is better for photos.",
			"body":    "July and August get all the attention, but they are also when the islands are hottest, priciest and most crowded. The ferries run full, the good tavernas need booking, and the midday light is flat and harsh.\n\nLate May to mid-June and September into early October are the sweet spot. The sea is warm enough to swim, the hill paths are still green rather than scorched, and the low sun in the evening turns every whitewashed lane gold. Prices drop, rooms open up, and you can walk into a taverna at eight and get a table by the water.\n\nIf your dates are fixed for high summer, aim for the smaller islands where the crowds thin out and build your day around an early swim and a late dinner.",
		},
		ru: map[string]any{
			"title":   "Лучшее время для посещения греческих островов",
			"excerpt": "В межсезонье меньше туристов, а свет лучше подходит для фотографий.",
			"body":    "Июль и август привлекают всё внимание, но именно в эти месяцы на островах жарче всего, дороже всего и больше всего людей. Паромы забиты под завязку, в хорошие таверны нужно бронировать столик заранее, а полуденный свет, плоский и резкий.\n\nКонец мая - середина июня и период с сентября по начало октября: оптимальное время. Море уже достаточно тёплое для купания, горные тропы всё ещё зелёные, а не выжженные солнцем, а низкое вечернее солнце превращает каждую белёную улочку в золото. Цены снижаются, номера освобождаются, и вы можете зайти в таверну в восемь вечера и получить столик у воды.\n\nЕсли ваши даты жёстко привязаны к разгару лета, выбирайте острова поменьше, где толпы редеют, и стройте день вокруг раннего купания и позднего ужина.",
		},
		lv: map[string]any{
			"title":   "Labākais laiks, lai apmeklētu Grieķijas salas",
			"excerpt": "Starpsezonā ir mazāk cilvēku un labāka gaisma fotografēšanai.",
			"body":    "Jūlijs un augusts piesaista visu uzmanību, taču tieši tad salās ir visnotaļ karstākais, dārgākais un pārpildītākais laiks. Prāmji ir pilni, labajās tavernās jārezervē galds iepriekš, bet dienas vidus gaisma ir plakana un skarba.\n\nMaija beigas līdz jūnija vidus un septembris līdz oktobra sākumam ir ideālais laiks. Jūra ir pietiekami silta peldēšanai, kalnu takas vēl zaļas, nevis izdegušas, bet zemā vakara saule pārvērš katru balti krāsoto ieliņu zeltā. Cenas krītas, istabas atbrīvojas, un jūs varat ieiet tavernā astoņos vakarā un dabūt galdu pie ūdens.\n\nJa jūsu datumi ir fiksēti vasaras karstumam, izvēlieties mazākas salas, kur pūļi kļūst retāki, un veidojiet dienu ap agru peldi un vēlu vakariņu.",
		},
	},
	{
		slug:      "packing-light-for-a-two-week-trip",
		published: jdate(2026, time.July, 28),
		en: map[string]any{
			"title":   "Packing light for a two-week trip",
			"excerpt": "One carry-on, three outfits you can mix, and a packable rain shell.",
			"body":    "The trick to two weeks in a carry-on is not smaller versions of everything. It is fewer things that all work together. Pick one colour base, add one accent, and make sure every top goes with every bottom.\n\nThree outfits is enough for two weeks if you can do a sink wash. Merino wool tops dry overnight and do not hold smell; two of those plus a linen shirt cover most situations, smart or scruffy. One pair of shoes you can walk ten kilometres in, plus flip-flops that weigh nothing.\n\nA packable rain shell earns its space anywhere. Skip the umbrella. Roll clothes rather than fold them, keep toiletries to 100ml, and leave a third of the bag empty for the things you will inevitably buy.",
		},
		ru: map[string]any{
			"title":   "Как собрать лёгкий чемодан на две недели путешествия",
			"excerpt": "Одна ручная кладь, три комплекта одежды, которые сочетаются между собой, и компактная непромокаемая куртка.",
			"body":    "Секрет двух недель в ручной клади - не в уменьшенных версиях всего подряд. Дело в меньшем количестве вещей, которые сочетаются друг с другом. Выберите один базовый цвет, добавьте один акцентный, и убедитесь, что каждый верх подходит к каждому низу.\n\nТрёх комплектов одежды достаточно на две недели, если вы готовы стирать вещи в раковине. Футболки из мериносовой шерсти высыхают за ночь и не впитывают запах; две такие футболки плюс льняная рубашка покрывают большинство ситуаций: от повседневных до более официальных. Одна пара обуви, в которой можно пройти десять километров, плюс шлёпанцы, которые ничего не весят.\n\nКомпактная непромокаемая куртка пригодится где угодно. Откажитесь от зонта. Сворачивайте одежду в рулон, а не складывайте, ограничьте туалетные принадлежности объёмом 100 мл и оставьте треть чемодана пустой, для вещей, которые вы неизбежно купите в поездке.",
		},
		lv: map[string]any{
			"title":   "Kā sapakoties viegli divu nedēļu ceļojumam",
			"excerpt": "Viena rokas bagāža, trīs apģērbu komplekti, ko var kombinēt, un salokāma lietusjaka.",
			"body":    "Triks, kā divas nedēļas iztikt ar rokas bagāžu, nav mazākas versijas no visa. Tas ir mazāk lietu, kas visas der kopā. Izvēlieties vienu bāzes krāsu, pievienojiet vienu akcenta krāsu un pārliecinieties, ka katrs augšdaļas gabals der pie katra apakšdaļas gabala.\n\nTrīs apģērbu komplekti pietiek divām nedēļām, ja varat mazgāt izlietnē. Merino vilnas krekli izžūst pa nakti un nesatur smaku; divi tādi plus lina krekls sedz lielāko daļu situāciju, gan smalkākas, gan ikdienišķas. Vieni apavi, kuros var noiet desmit kilometrus, plus čības, kas neko nesver.\n\nSalokāma lietusjaka ir vērtīga jebkur. Izlaidiet lietussargu. Ripiniet drēbes, nevis lokiet, ierobežojiet higiēnas piederumus līdz 100 ml un atstājiet trešdaļu somas tukšu lietām, ko neizbēgami iepirksiet ceļā.",
		},
	},
	{
		slug:      "inside-our-kyoto-small-group-trail",
		published: jdate(2026, time.July, 9),
		en: map[string]any{
			"title":   "Seeing Kyoto before the crowds",
			"excerpt": "Why an early start beats any shortcut, and what to plan for the first hours.",
			"body":    "Kyoto rewards the early riser more than almost anywhere. Fushimi Inari at seven in the morning is a quiet corridor of gates and birdsong. The same path at eleven is a slow shuffle behind selfie sticks.\n\nSo start early, ideally by half past six. Go to the most popular sites first, the shrines and the bamboo grove, and leave the quieter neighbourhoods for later in the day. A small group or a few friends can move faster than a coach party, and you can adjust the route on the day.\n\nThe pay-off is a version of Kyoto that most visitors never see: gravel raked and empty, moss still wet, a monk sweeping the steps. By mid-morning, when the crowds build, you are already on to the next quiet thing.",
		},
		ru: map[string]any{
			"title":   "Как увидеть Киото до толп туристов",
			"excerpt": "Почему ранний старт лучше любых лайфхаков и что запланировать на первые часы.",
			"body":    "Киото вознаграждает тех, кто встаёт рано, больше, чем почти любое другое место. Фусими Инари в семь утра - тихий коридор из ворот-тории и птичьего пения. Тот же путь в одиннадцать - медленное шарканье позади селфи-палок.\n\nПоэтому начинайте рано, лучше всего к половине седьмого. Сначала идите в самые популярные места, к святилищам и бамбуковой роще, а тихие районы оставьте на вторую половину дня. Небольшая группа или пара друзей двигается быстрее, чем толпа с автобуса, и маршрут можно менять по ходу дня.\n\nНаграда - Киото, которого большинство посетителей никогда не видят: разровненный пустой гравий, ещё влажный мох, монах, подметающий ступени. К середине утра, когда собираются толпы, вы уже направляетесь к следующему тихому месту.",
		},
		lv: map[string]any{
			"title":   "Kā redzēt Kioto pirms pūļiem",
			"excerpt": "Kāpēc agrs starts ir labāks par jebkuru īsceļu un ko ieplānot pirmajām stundām.",
			"body":    "Kioto atalgo agros cēlājus vairāk nekā gandrīz jebkura cita vieta. Fušimi Inari svētnīca septiņos no rīta ir kluss vārtu un putnu dziesmu koridors. Tas pats ceļš vienpadsmitos ir lēna grūšanās aiz selfiju nūjām.\n\nTāpēc sāciet agri, vislabāk ap pulksten sešiem trīsdesmit. Vispirms dodieties uz vispopulārākajām vietām, svētnīcām un bambusa birzi, bet mierīgākos rajonus atstājiet dienas otrajai pusei. Neliela grupa vai daži draugi pārvietojas ātrāk nekā autobusa ekskursanti, un maršrutu var pielāgot tajā pašā dienā.\n\nAtlīdzība ir Kioto versija, ko lielākā daļa apmeklētāju nekad neredz: nogrābts un tukšs grants, vēl mitras sūnas, mūks, kas slauka kāpnes. Līdz vēlam rītam, kad pūļi sāk pieaugt, jūs jau esat ceļā uz nākamo klusuma vietu.",
		},
	},
}

// seedJournalContent merges localised title/excerpt/body and a real
// published date onto each journal post, upserting on every boot.
func seedJournalContent(db *gorm.DB) error {
	for _, c := range journalSeed {
		published := c.published
		updates := map[string]any{
			"translations": tr(map[string]map[string]any{
				"en": c.en,
				"ru": c.ru,
				"lv": c.lv,
			}),
			"published_at": &published,
		}
		if err := db.Model(&models.JournalPost{}).
			Where("slug = ?", c.slug).Updates(updates).Error; err != nil {
			return err
		}
	}
	return nil
}
