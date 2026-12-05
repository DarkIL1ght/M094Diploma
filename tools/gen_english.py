"""Генерирует свой контент английского в seed: content/seed/english/*.json (S-07).

Запуск: python -X utf8 tools/gen_english.py content/seed
Перенесено из генератора ExamPrep: темы english-1…13. Вопрос — ext_id en-N-qM (N — тема, M — номер в теме):
новые вопросы — только в конец списков темы, иначе сдвинутся ext_id и прогресс. Аудирование — текст для озвучки
(listen_text, en-GB).
"""
import random
import sys

from seedgen import H, L, P, Q, T, Seed, section


def q(sub, prompt, options, passage="", listen="", retired=False):
    return {"sub": sub, "prompt": prompt, "options": options, "passage": passage, "listen": listen, "retired": retired}


def c(sub, sentence, options):
    return q(sub, "Choose the correct option: " + sentence, options)


seed = Seed("english", "en", listen_lang="en-GB")


def build(index, title, sections, questions):
    return seed.topic(index, index, title, sections, questions)


# ---------------- english-1: грамматика и лексика ----------------

grammar_sections = [
    section(
        "Артикли a / an / the", "lesson",
        L("**a / an** — один из многих, впервые упоминаем: `a book`, `an hour` (an — перед гласным **звуком**).",
          "**the** — конкретный, уже известный или единственный: `the sun`, `the book I bought`.",
          "**без артикля** — исчисляемые во множественном и неисчисляемые в общем смысле: `Cats like fish.`, `Water is vital.`"),
        Q("a university (звук [ju:]), an honest man (h не читается)."),
    ),
    section(
        "Предлоги времени и места", "lesson",
        T(["Предлог", "Время", "Место"],
          ["at", "at 7 o'clock, at night, at the weekend", "at the door, at work, at the station"],
          ["on", "on Monday, on 5 May, on my birthday", "on the table, on the wall, on the second floor"],
          ["in", "in May, in 2026, in the morning, in summer", "in the room, in Almaty, in a box"]),
        P("Порядок от точного к общему: **at** (точка) → **on** (день, поверхность) → **in** (период, пространство)."),
    ),
    section(
        "Модальные глаголы", "lesson",
        T(["Глагол", "Значение", "Пример"],
          ["can / could", "умение, возможность, просьба", "She can swim. Could you help me?"],
          ["must", "обязанность по мнению говорящего, уверенность", "I must finish it. He must be tired."],
          ["have to", "обязанность по обстоятельствам", "I have to wear a uniform."],
          ["should", "совет", "You should see a doctor."],
          ["may / might", "разрешение, предположение", "It might rain."],
          ["mustn't / don't have to", "запрет / нет необходимости", "You mustn't smoke. You don't have to come."]),
        P("После модального глагола — инфинитив **без to**: `He can swim`, не `He can to swim`."),
    ),
    section(
        "Условные предложения", "lesson",
        T(["Тип", "Если-часть", "Главная часть", "Смысл"],
          ["Zero", "Present Simple", "Present Simple", "общая истина"],
          ["First", "Present Simple", "will + V", "реальное будущее"],
          ["Second", "Past Simple", "would + V", "нереальное настоящее"],
          ["Third", "Past Perfect", "would have + V3", "нереальное прошлое"]),
        Q("If I had more time, I would learn Japanese. If I had known, I would have helped."),
        P("После **if** будущее время не ставится: `If it rains, we will stay home`."),
    ),
    section(
        "Пассивный залог", "lesson",
        P("Формула: **be + V3** (третья форма). Время показывает глагол `be`."),
        T(["Время", "Пассив"],
          ["Present Simple", "The room is cleaned every day."],
          ["Past Simple", "The bridge was built in 1990."],
          ["Present Perfect", "The work has been done."],
          ["Future Simple", "The results will be published."],
          ["с модальным", "It must be checked."]),
    ),
    section(
        "Словообразование и лексика", "lesson",
        T(["Суффикс", "Часть речи", "Пример"],
          ["-tion, -ment, -ness, -ity", "существительное", "decision, development, kindness, ability"],
          ["-ful, -less, -ous, -able, -ive", "прилагательное", "useful, careless, dangerous, readable, active"],
          ["-ly", "наречие", "quickly, carefully"],
          ["-ize, -en", "глагол", "realize, strengthen"]),
        L("Приставки отрицания: `un-` (unhappy), `in-/im-` (impossible), `dis-` (disagree), `ir-` (irregular).",
          "Частые phrasal verbs: `look for` — искать, `give up` — бросить, `put off` — отложить, `find out` — выяснить, `turn down` — отклонить."),
    ),
    section(
        "Шпаргалка", "cheatsheet",
        L("an — перед гласным **звуком**: an hour, a university.",
          "at 5 pm / on Monday / in May.",
          "Модальный глагол + V без to.",
          "Second: If + Past, would + V. Third: If + Past Perfect, would have + V3.",
          "Passive: be (в нужном времени) + V3."),
    ),
]

grammar_q = [
    c(0, "She is ___ honest person.", ["an", "a", "the", "—"]),
    c(0, "___ sun rises in the east.", ["The", "A", "An", "—"]),
    c(0, "He wants to study at ___ university in Astana.", ["a", "an", "the", "—"]),
    c(0, "I usually drink ___ coffee in the morning.", ["—", "a", "an", "the"]),
    c(1, "The meeting starts ___ 9 o'clock.", ["at", "on", "in", "by"]),
    c(1, "My birthday is ___ 12 March.", ["on", "in", "at", "to"]),
    c(1, "We moved to Almaty ___ 2019.", ["in", "on", "at", "for"]),
    c(1, "The keys are ___ the table.", ["on", "in", "at", "into"]),
    c(2, "You look ill. You ___ see a doctor.", ["should", "can", "may", "would"]),
    c(2, "Students ___ use phones during the exam. It is forbidden.", ["mustn't", "don't have to", "needn't", "can"]),
    c(2, "Tomorrow is a holiday, so you ___ get up early.", ["don't have to", "mustn't", "can't", "shouldn't to"]),
    c(2, "She ___ speak three languages when she was ten.", ["could", "can", "must", "should"]),
    c(3, "If you heat ice, it ___.", ["melts", "will melt", "would melt", "melted"]),
    c(3, "If it rains tomorrow, we ___ at home.", ["will stay", "stay", "would stay", "stayed"]),
    c(3, "If I ___ rich, I would travel around the world.", ["were", "am", "will be", "have been"]),
    c(3, "If she had studied harder, she ___ the exam.", ["would have passed", "would pass", "will pass", "passed"]),
    c(4, "This bridge ___ in 1990.", ["was built", "built", "is building", "has built"]),
    c(4, "English ___ in many countries.", ["is spoken", "speaks", "is speaking", "spoken"]),
    c(4, "The results ___ next week.", ["will be published", "will publish", "are publishing", "published"]),
    c(4, "The report has already ___.", ["been written", "written", "be written", "being written"]),
    c(5, "His ___ to leave surprised everyone. (DECIDE)", ["decision", "decide", "decisive", "decidedly"]),
    c(5, "Be ___ with that knife — it is sharp. (CARE)", ["careful", "careless", "carefully", "care"]),
    c(5, "It is ___ to finish this in one day. (POSSIBLE)", ["impossible", "unpossible", "dispossible", "inpossible"]),
    q(5, "Choose the phrasal verb that means «отложить»: We had to ___ the meeting until Friday.",
      ["put off", "give up", "find out", "look for"]),
    q(5, "Choose the word closest in meaning to «essential».", ["necessary", "optional", "expensive", "difficult"]),
]

# ---------------- english-2: чтение ----------------

LIBRARY = (
    "The city library opened a new digital centre last month. Visitors can now borrow e-readers, use 3D printers "
    "and attend free programming workshops on Saturdays. The centre is open from 10 a.m. to 8 p.m. on weekdays, "
    "but it closes at 4 p.m. at weekends.\n\n"
    "According to the head librarian, the number of young visitors has doubled since the opening. However, some "
    "older readers complain that the reading hall has become noisier. The library plans to build a separate quiet "
    "room by the end of the year."
)

TEA = (
    "Tea was first drunk in China thousands of years ago. At first it was used mainly as a medicine, and only later "
    "did it become an everyday drink. Traders carried tea along the Silk Road, and by the seventeenth century it had "
    "reached Europe.\n\n"
    "In Kazakhstan, tea is an important part of hospitality. Guests are usually offered tea with milk, and the host "
    "pours only a small amount into each cup so that it stays hot and can be refilled many times. Refusing tea may "
    "seem impolite, so many guests accept at least one cup."
)

reading_sections = [
    section(
        "Как читать текст на тесте", "lesson",
        H("Порядок работы"),
        L("Сначала прочитайте **вопросы**, потом текст: так вы знаете, что искать.",
          "Вопрос о главной мысли — ответ охватывает весь текст, а не один абзац.",
          "Вопрос о детали — найдите ключевое слово вопроса в тексте и читайте рядом.",
          "**True / False / Not given**: «not given» — в тексте об этом нет ни слова."),
        H("Ловушки"),
        L("Вариант дословно повторяет слова текста, но меняет смысл (например, weekdays ↔ weekends).",
          "Слова-обобщения: always, all, never, only — проверяйте, сказано ли так в тексте.",
          "Синонимы: в тексте `doubled`, в ответе `increased twofold`."),
    ),
    section(
        "Шпаргалка", "cheatsheet",
        T(["Тип вопроса", "Что делать"],
          ["Main idea", "общая тема всех абзацев"],
          ["Detail", "ключевое слово → место в тексте"],
          ["Vocabulary in context", "подставьте вариант в предложение"],
          ["Inference", "вывод, который следует из текста, но не сказан прямо"],
          ["True / False / Not given", "не додумывать из своих знаний"]),
    ),
]

reading_q = [
    q(0, "What is the text mainly about?",
      ["A new digital centre at the city library and its effects", "How to use a 3D printer",
       "Why older people do not like libraries", "The history of the city library"], LIBRARY),
    q(0, "When does the centre close on Saturdays?", ["At 4 p.m.", "At 8 p.m.", "At 10 a.m.", "It is closed on Saturdays"], LIBRARY),
    q(0, "What has happened since the centre opened?",
      ["The number of young visitors has doubled", "The reading hall has been closed",
       "Older readers have stopped coming", "The library has started charging for workshops"], LIBRARY),
    q(0, "Why does the library plan to build a quiet room?",
      ["Because some readers complain about noise", "Because there are not enough e-readers",
       "Because the workshops need more space", "Because young visitors asked for it"], LIBRARY),
    q(0, "According to the text, the programming workshops are…", ["free", "expensive", "online only", "for older readers"], LIBRARY),
    q(0, "In the phrase «the number of young visitors has doubled», «doubled» means…",
      ["became two times bigger", "became smaller", "stayed the same", "became a little bigger"], LIBRARY),
    q(0, "Tea was first used mainly as…", ["a medicine", "an everyday drink", "a gift for traders", "money"], TEA),
    q(0, "How did tea reach Europe?", ["Traders carried it along the Silk Road", "It was first grown in Europe",
                                       "Doctors brought it from Kazakhstan", "The text does not say"], TEA),
    q(0, "Why does the host pour only a little tea into each cup?",
      ["So that the tea stays hot and can be refilled", "Because tea is very expensive",
       "Because guests do not like tea", "Because it is a medicine"], TEA),
    q(0, "Which statement is NOT GIVEN in the text?",
      ["Green tea is more popular than black tea in Kazakhstan", "Tea was first drunk in China",
       "Guests in Kazakhstan are usually offered tea with milk", "Refusing tea may seem impolite"], TEA),
    q(0, "What can we infer from the second paragraph?",
      ["Offering tea is a way of showing respect to guests", "Kazakh people rarely drink tea",
       "Guests must drink at least five cups", "Tea with milk was invented in Europe"], TEA),
]

# ---------------- english-3: аудирование ----------------
# Тексты озвучивает браузер; диалог — одной речью, поэтому реплики подписаны именами.

STATION = (
    "Attention, please. The 9:15 train to Astana is delayed by forty minutes because of snow on the line. "
    "It will now leave at 9:55 from platform 4, not platform 2. Passengers with tickets for this train can wait "
    "in the waiting room on the first floor, where free tea is available. We apologise for the delay."
)

DOCTOR = (
    "Receptionist: Good morning, City Clinic. How can I help you? "
    "Aliya: Hello. I'd like to make an appointment with Doctor Brown, please. "
    "Receptionist: Doctor Brown is fully booked on Monday. Would Wednesday at half past three suit you? "
    "Aliya: Wednesday is fine, but could it be a bit earlier? I have a lecture at four. "
    "Receptionist: There is a free slot at two o'clock. "
    "Aliya: Perfect, I'll take it. "
    "Receptionist: Please bring your ID card and arrive ten minutes early."
)

LECTURE = (
    "Today we will talk about why people forget new words. Research shows that we lose about half of new "
    "information within one day if we do not review it. The good news is that short reviews help a lot. "
    "If you repeat a word after one day, then after three days, and then after a week, you are much more likely "
    "to remember it for months. This method is called spaced repetition. Many language apps use it, but you can "
    "also do it with simple paper cards."
)

COURSE = (
    "Daniyar: Hi Sara. Are you going to take the evening English course this term? "
    "Sara: I wanted to, but it starts at seven, and I finish work at half past six. That's too tight for me. "
    "Daniyar: There's also an online group on Saturday mornings. "
    "Sara: Really? That sounds better. Is it more expensive? "
    "Daniyar: No, it's actually cheaper, because you don't pay for the classroom. "
    "Sara: Great, then I'll sign up for the online group."
)

listening_sections = [
    section(
        "Как слушать запись", "lesson",
        H("Порядок работы"),
        L("До прослушивания прочитайте вопрос и варианты: заранее понятно, что ловить (время, место, причину).",
          "Первое прослушивание — общий смысл, второе — детали. На пробном КТ запись можно включить **2 раза**.",
          "Ответ часто звучит **после** поправки: «not platform 2, but platform 4», «a bit earlier?»."),
        H("Ловушки"),
        L("В записи звучат несколько чисел и времён — верное то, на котором остановились.",
          "Варианты-отвлекатели повторяют слова из записи, но в другом смысле.",
          "Время: `half past three` = 3:30, `a quarter to five` = 4:45."),
        Q("Записи озвучивает синтез речи браузера. Расшифровка появляется после ответа."),
    ),
]

listening_q = [
    q(0, "Why is the train delayed?", ["Because of snow on the line", "Because of a technical problem",
                                       "Because the driver is late", "Because the platform is closed"], listen=STATION),
    q(0, "What time will the train leave now?", ["At 9:55", "At 9:15", "At 9:40", "At 10:15"], listen=STATION),
    q(0, "Which platform will the train leave from?", ["Platform 4", "Platform 2", "Platform 1", "Platform 9"], listen=STATION),
    q(0, "When is Aliya's appointment?", ["On Wednesday at two o'clock", "On Monday at two o'clock",
                                          "On Wednesday at half past three", "On Wednesday at four o'clock"], listen=DOCTOR),
    q(0, "Why does Aliya want an earlier time?", ["She has a lecture at four", "She works in the afternoon",
                                                  "The doctor leaves at three", "She has another appointment"], listen=DOCTOR),
    q(0, "What should Aliya bring?", ["Her ID card", "Her medical report", "A photo", "Nothing"], listen=DOCTOR),
    q(0, "According to the speaker, how much new information do we lose within one day without review?",
      ["About half", "Almost all", "About ten percent", "None of it"], listen=LECTURE),
    q(0, "What is the method of reviewing words after a day, three days and a week called?",
      ["Spaced repetition", "Fast reading", "Paper learning", "Daily testing"], listen=LECTURE),
    q(0, "What does the speaker say about paper cards?",
      ["They can be used for the same method", "They are better than apps", "They do not work", "They are expensive"], listen=LECTURE),
    q(0, "Why can't Sara take the evening course?", ["She finishes work too late", "It is too expensive",
                                                     "She does not like evening classes", "The course is full"], listen=COURSE),
    q(0, "When does the online group meet?", ["On Saturday mornings", "On weekday evenings", "On Sunday afternoons", "Every day at seven"], listen=COURSE),
    q(0, "Why is the online group cheaper?", ["Students don't pay for the classroom", "It has fewer lessons",
                                              "The teacher is a student", "It lasts only one month"], listen=COURSE),
]

# ---------------- дописано позже: чтение ----------------

NOTICE = (
    "SPORTS CENTRE — NEW OPENING HOURS\n\n"
    "From 1 November the swimming pool will open at 6:30 a.m. instead of 7:00 a.m. on weekdays. "
    "At weekends the opening time stays the same. The gym will now close at 11 p.m., one hour later than before. "
    "Members who want to use the sauna must book a time at reception at least one day in advance. "
    "Children under 12 can use the pool only with an adult."
)

EMAIL = (
    "Hi Tom,\n\n"
    "Thanks for your email. I'm sorry I couldn't come to your birthday party last Saturday — my flight from Almaty "
    "was cancelled because of the fog, and I had to stay at the airport hotel. I finally got home on Sunday evening.\n\n"
    "I've bought you a small present: a book about the history of computers. I know you love that topic. "
    "Shall we meet for coffee next week? I'm free on Tuesday and Thursday after five.\n\n"
    "Best wishes,\nAidana"
)

PLASTIC = (
    "Every year millions of tonnes of plastic end up in the oceans. Large pieces are dangerous for animals: turtles "
    "and birds often mistake plastic bags for food. However, scientists are now even more worried about microplastics "
    "— tiny pieces smaller than five millimetres. They are produced when larger objects break down, and they are also "
    "found in some cosmetics and clothes.\n\n"
    "Microplastics have been discovered in fish, salt and even drinking water. Researchers do not yet fully understand "
    "how they affect human health, but many countries have already banned microplastics in cosmetics as a precaution."
)

OPINION = (
    "Some people say that university lectures are no longer necessary because everything can be found online. "
    "I disagree. Of course, videos and online courses are useful, and I watch them myself. But a good lecture is more "
    "than information. Students can ask questions immediately, discuss ideas with each other and learn how an expert "
    "thinks about a problem.\n\n"
    "In my view, the best solution is to combine both: watch short videos at home and use class time for discussion "
    "and practice. This way, lectures become more active and students remember more."
)

reading_q += [
    q(0, "What changes on weekdays from 1 November?", ["The pool opens half an hour earlier", "The pool opens at 7:00 a.m.",
                                                       "The gym closes one hour earlier", "The sauna is closed"], NOTICE),
    q(0, "What must members do to use the sauna?", ["Book a time at reception a day before", "Pay extra at the entrance",
                                                    "Come before 6:30 a.m.", "Bring a child"], NOTICE),
    q(0, "Which statement is TRUE according to the notice?",
      ["Children under 12 cannot swim without an adult", "The weekend opening time will change",
       "The gym will close at 10 p.m.", "The pool is only for adults"], NOTICE),
    q(0, "Why didn't Aidana come to the party?", ["Her flight was cancelled because of fog", "She was ill",
                                                  "She forgot about it", "She had to work on Saturday"], EMAIL),
    q(0, "What present has Aidana bought?", ["A book about the history of computers", "A new computer",
                                             "A ticket to Almaty", "A coffee machine"], EMAIL),
    q(0, "What does Aidana suggest?", ["Meeting for coffee next week", "Having another party",
                                       "Travelling together", "Calling on Sunday"], EMAIL),
    q(0, "When did Aidana get home?", ["On Sunday evening", "On Saturday night", "On Tuesday after five", "The text does not say"], EMAIL),
    q(0, "What is the main topic of the text?", ["Plastic pollution, especially microplastics", "How turtles find food",
                                                 "The history of plastic", "Why cosmetics are expensive"], PLASTIC),
    q(0, "What are microplastics?", ["Pieces of plastic smaller than five millimetres", "Large plastic bags",
                                     "A type of fish", "Plastic made from salt"], PLASTIC),
    q(0, "Why have many countries banned microplastics in cosmetics?",
      ["As a precaution, because the effects on health are not fully known", "Because they are proven to cause illness",
       "Because cosmetics became too cheap", "Because turtles eat cosmetics"], PLASTIC),
    q(0, "In the phrase «as a precaution», «precaution» means…",
      ["something done to prevent possible harm", "a scientific discovery", "a punishment", "a type of cosmetics"], PLASTIC),
    q(0, "Which statement is NOT GIVEN in the text?",
      ["Microplastics cause cancer", "Microplastics have been found in salt",
       "Birds sometimes eat plastic bags", "Some clothes contain microplastics"], PLASTIC),
    q(0, "What is the author's opinion about university lectures?",
      ["They are still useful, especially combined with online materials", "They are no longer necessary",
       "They should be replaced by videos", "They are only for experts"], OPINION),
    q(0, "According to the author, what is an advantage of a lecture?",
      ["Students can ask questions immediately", "It is shorter than a video", "It does not need a teacher", "It is free"], OPINION),
    q(0, "What does the author suggest doing at home?", ["Watching short videos", "Writing lectures",
                                                         "Discussing ideas with experts", "Nothing"], OPINION),
    q(0, "The author says «I watch them myself» to show that…",
      ["he or she is not against online materials", "videos are boring", "lectures are online", "he or she is a teacher"], OPINION),
]

# ---------------- дописано позже: аудирование ----------------

SHOP = (
    "Assistant: Good afternoon. Can I help you? "
    "Customer: Yes, I bought this jacket here last week, but it's too small. Can I change it for a bigger size? "
    "Assistant: Of course. Do you have the receipt? "
    "Customer: Yes, here it is. "
    "Assistant: I'm afraid we don't have size large in blue any more. We have it in black or grey. "
    "Customer: Black is fine. "
    "Assistant: Here you are. The price is the same, so you don't need to pay anything extra."
)

BANK = (
    "Thank you for calling Central Bank. Our offices are open from nine a.m. to six p.m., Monday to Friday. "
    "If you have lost your card, press one, and we will block it immediately. To check your balance, press two. "
    "For questions about loans, please visit our website or come to any office with your ID. "
    "Calls may be recorded to improve our service."
)

INTERVIEW = (
    "Host: Today our guest is Marat, who started a small coffee shop two years ago. Marat, why coffee? "
    "Marat: Honestly, I wanted to be a programmer. But during my studies I worked as a barista and fell in love with the job. "
    "Host: What was the hardest part? "
    "Marat: Not the coffee, but the money. For the first year I hardly earned anything, and I almost closed the shop. "
    "Host: And now? "
    "Marat: Now we have regular customers, and next spring we are opening a second shop near the university."
)

SLEEP_TALK = (
    "Many students sleep less before exams because they want more time to study. But research shows this is a mistake. "
    "When we sleep, the brain organises what we learned during the day. Students who sleep at least seven hours usually "
    "remember more than those who study all night. So my advice is simple: study in the afternoon, stop an hour before "
    "bed, and do not use your phone in the last thirty minutes."
)

TRIP = (
    "Guide: Good morning, everyone, and welcome to the tour. We'll start at the old fortress, then walk to the central "
    "market, where you'll have forty-five minutes of free time. Lunch is at one o'clock at a traditional restaurant — it's "
    "already included in the price. After lunch we'll take the cable car up the mountain. Please wear comfortable shoes, "
    "and don't forget that the bus leaves the mountain at five sharp."
)

listening_q += [
    q(0, "Why does the customer want to change the jacket?", ["It is too small", "It is the wrong colour", "It is broken", "It is too expensive"], listen=SHOP),
    q(0, "What colour does the customer choose?", ["Black", "Blue", "Grey", "White"], listen=SHOP),
    q(0, "How much extra does the customer pay?", ["Nothing", "The difference in price", "Ten percent", "The full price again"], listen=SHOP),
    q(0, "What should you press if you have lost your card?", ["One", "Two", "Three", "Zero"], listen=BANK),
    q(0, "How can you get information about loans?", ["On the website or in an office with ID", "By pressing two",
                                                      "Only by phone", "By email"], listen=BANK),
    q(0, "When are the bank offices open?", ["9 a.m. to 6 p.m., Monday to Friday", "9 a.m. to 6 p.m., every day",
                                             "24 hours a day", "Only on weekends"], listen=BANK),
    q(0, "What did Marat originally want to be?", ["A programmer", "A barista", "A teacher", "A banker"], listen=INTERVIEW),
    q(0, "What was the hardest part of starting the business?", ["Money", "Making coffee", "Finding customers in the second year", "Learning languages"], listen=INTERVIEW),
    q(0, "What are Marat's plans?", ["To open a second shop near the university", "To close the shop",
                                     "To become a programmer", "To move abroad"], listen=INTERVIEW),
    q(0, "What does the speaker say about studying all night?", ["It is a mistake", "It is the best method",
                                                                 "It helps you remember more", "It is necessary before exams"], listen=SLEEP_TALK),
    q(0, "How many hours of sleep does the speaker mention?", ["At least seven", "At least five", "About nine", "Exactly eight"], listen=SLEEP_TALK),
    q(0, "What should students avoid in the last thirty minutes before bed?", ["Using their phone", "Studying in the afternoon",
                                                                               "Drinking water", "Reading books"], listen=SLEEP_TALK),
    q(0, "Where does the tour start?", ["At the old fortress", "At the central market", "At the restaurant", "At the cable car"], listen=TRIP),
    q(0, "What is included in the price?", ["Lunch", "Free time at the market", "Comfortable shoes", "A taxi"], listen=TRIP),
    q(0, "What time does the bus leave the mountain?", ["At five o'clock", "At one o'clock", "At a quarter to five", "At six o'clock"], listen=TRIP),
]

# ---------------- дописано к зимнему КТ 2026: грамматика ----------------

grammar_q += [
    c(0, "My brother is ___ engineer.", ["an", "a", "the", "—"]),
    c(0, "___ Amazon is the largest river in South America.", ["The", "A", "An", "—"]),
    c(0, "We had ___ lunch at a small café near the station.", ["—", "a", "an", "the"]),
    c(1, "The train arrives ___ the evening.", ["in", "on", "at", "by"]),
    c(1, "He was born ___ a cold winter morning.", ["on", "in", "at", "by"]),
    c(2, "You ___ be tired after such a long flight. Sit down and relax.", ["must", "mustn't", "have to", "should to"]),
    c(2, "I can't find my phone. I ___ have left it in the taxi.", ["might", "must to", "should", "can"]),
    c(2, "___ you open the window, please?", ["Could", "Must", "Should", "Have"]),
    c(3, "___ you hurry, you will miss the bus.", ["Unless", "If", "When", "As soon as"]),
    c(3, "If I ___ you, I would apologise.", ["were", "am", "will be", "had"]),
    c(3, "If I had taken that job, I ___ in London now.", ["would be living", "will live", "would have lived", "lived"]),
    c(4, "The new hospital ___ at the moment.", ["is being built", "is building", "builds", "has built"]),
    c(4, "The letter ___ by my grandfather fifty years ago.", ["was written", "has been written", "wrote", "is written"]),
    c(4, "Mobile phones must ___ off during the exam.", ["be switched", "switch", "be switching", "switched"]),
    c(5, "The ___ of the new road took three years. (CONSTRUCT)", ["construction", "constructive", "constructing", "constructor"]),
    c(5, "She answered all the questions ___. (CORRECT)", ["correctly", "correct", "correction", "corrective"]),
    c(5, "The instructions were so ___ that nobody understood them. (CLEAR)", ["unclear", "clearly", "clarity", "clear"]),
]

# ---------------- дописано к зимнему КТ 2026: чтение ----------------

SCHOLARSHIP = (
    "SCHOLARSHIP FOR MASTER'S STUDENTS\n\n"
    "The Future Engineers Foundation offers ten scholarships for students who are starting a master's programme in "
    "information technology this year. Each scholarship covers full tuition and pays a monthly allowance of 150,000 tenge "
    "for two years.\n\n"
    "To apply, candidates must have a bachelor's degree with an average grade of at least 3.0 (out of 4.0) and send a "
    "motivation letter of no more than 500 words. Applications close on 15 January. Shortlisted candidates will be invited "
    "to an online interview in February. Students who already receive another scholarship cannot apply."
)

BEES = (
    "Bees are famous for making honey, but their most important job is pollination. When a bee visits a flower to collect "
    "nectar, pollen sticks to its body and is carried to the next flower. This allows plants to produce fruit and seeds. "
    "About a third of the food we eat, including apples, almonds and tomatoes, depends at least partly on pollinators.\n\n"
    "In recent decades the number of bees has fallen in many parts of the world. Scientists name several causes: pesticides, "
    "the loss of wild flowers and diseases. Some farmers now plant strips of wild flowers between their fields, and several "
    "cities have started keeping beehives on the roofs of buildings."
)

BIOGRAPHY = (
    "Aigerim Sadykova grew up in a small village in the north of Kazakhstan, where the nearest library was twenty "
    "kilometres away. As a teenager she taught herself programming from old books and a borrowed laptop. At eighteen she "
    "won a national olympiad in informatics and received a grant to study in Almaty.\n\n"
    "After university, she worked for five years at a large bank, but she felt that her work did not help ordinary people. "
    "In 2021 she left the bank and founded a non-profit project that brings free coding lessons to village schools. Today "
    "more than three thousand children take part, and most of the teachers are former students of the project."
)

REMOTE = (
    "Two employees describe working from home.\n\n"
    "Dana: Since my company allowed remote work, I save almost two hours a day that I used to spend in traffic. I can "
    "concentrate better at home because nobody interrupts me. The only problem is that I sometimes work too long, because "
    "there is no clear end to the day.\n\n"
    "Yerlan: I tried working from home for six months, but I went back to the office. I missed talking to my colleagues, and "
    "it was harder to solve problems quickly without meeting face to face. Still, I think one or two days at home per week "
    "would be the best option for most people."
)

reading_q += [
    q(0, "Who can apply for the scholarship?", ["Students starting an IT master's programme this year", "Any bachelor's student",
                                                "Students who already have another scholarship", "Only students from abroad"], SCHOLARSHIP),
    q(0, "For how long is the monthly allowance paid?", ["Two years", "One year", "Ten months", "Until 15 January"], SCHOLARSHIP),
    q(0, "What is the maximum length of the motivation letter?", ["500 words", "150 words", "Four pages", "The text does not say"], SCHOLARSHIP),
    q(0, "What happens in February?", ["Shortlisted candidates have an online interview", "Applications close",
                                       "The first allowance is paid", "The foundation chooses new subjects"], SCHOLARSHIP),
    q(0, "Which statement is NOT GIVEN in the text?",
      ["Most scholarships are given to women", "Each scholarship covers full tuition",
       "There are ten scholarships", "Applications close on 15 January"], SCHOLARSHIP),
    q(0, "What is the main idea of the text?", ["Bees are vital for food production, but their numbers are falling",
                                                "Honey is healthier than sugar", "How to keep bees on a roof",
                                                "Why tomatoes need a lot of water"], BEES),
    q(0, "According to the text, about how much of our food depends on pollinators?",
      ["About a third", "Almost all", "About half", "Less than ten percent"], BEES),
    q(0, "In the phrase «the number of bees has fallen», «fallen» means…",
      ["decreased", "increased", "stayed the same", "become dangerous"], BEES),
    q(0, "Which of these is NOT mentioned as a cause of the problem?", ["Cold winters", "Pesticides", "The loss of wild flowers", "Diseases"], BEES),
    q(0, "What can we infer from the second paragraph?", ["People are taking steps to help bees", "Bees will disappear next year",
                                                          "Farmers have stopped using pesticides", "Bees cannot live in cities"], BEES),
    q(0, "What problem did Aigerim have as a child?", ["The nearest library was far away", "She had no computer at school",
                                                       "Her school was closed", "She did not like reading"], BIOGRAPHY),
    q(0, "How did Aigerim learn programming?", ["She taught herself from old books", "At a coding school in Almaty",
                                                "From her colleagues at the bank", "In an online course"], BIOGRAPHY),
    q(0, "Why did Aigerim leave the bank?", ["She felt her work did not help ordinary people", "The salary was too low",
                                             "The bank closed", "She moved abroad"], BIOGRAPHY),
    q(0, "In the phrase «founded a non-profit project», «founded» means…", ["started, created", "found again", "closed", "paid for"], BIOGRAPHY),
    q(0, "Which statement is TRUE according to the text?",
      ["Many teachers in the project were once its students", "The coding lessons are expensive",
       "The project works only in Almaty", "Aigerim won an international olympiad"], BIOGRAPHY),
    q(0, "What advantage of remote work does Dana mention?", ["She saves time on travel", "She earns more money",
                                                              "She meets more colleagues", "She works fewer hours"], REMOTE),
    q(0, "What is Dana's problem with working from home?", ["She sometimes works too long", "She cannot concentrate",
                                                            "Her internet is slow", "Her manager calls her too often"], REMOTE),
    q(0, "Why did Yerlan go back to the office?", ["He missed talking to his colleagues", "His home was too noisy",
                                                   "His company stopped remote work", "He lived too far from the city"], REMOTE),
    q(0, "What does Yerlan suggest?", ["Working from home one or two days a week", "Always working from home",
                                       "Never working from home", "Working only in the evenings"], REMOTE),
    q(0, "In the phrase «without meeting face to face», «face to face» means…", ["in person", "by email", "on the phone", "very quickly"], REMOTE),
]

# ---------------- дописано к зимнему КТ 2026: аудирование ----------------

DORM = (
    "Officer: Good morning. Are you here to check in to the dormitory? "
    "Asel: Yes. My name is Asel Nurlanova. I booked a room for the autumn term. "
    "Officer: Let me see... Yes, room 312 on the third floor. It's a double room, so you'll share it with another student. "
    "Asel: Is there a kitchen on the floor? "
    "Officer: There's one kitchen on each floor, and the laundry is in the basement. Please remember that guests must leave "
    "the building by ten p.m. "
    "Asel: All right. And when do I pay? "
    "Officer: The first payment is due by the fifth of September. You can pay online or here at the office."
)

AIRPORT = (
    "Good evening, ladies and gentlemen. This is an announcement for passengers on flight KC 921 to Istanbul. Because of bad "
    "weather in Istanbul, the departure has been moved from 18:20 to 19:45. Boarding will now begin at 19:05 at gate 14 "
    "instead of gate 9. Passengers are reminded that each person may take one piece of hand luggage weighing no more than "
    "eight kilograms. Meal vouchers are available at the information desk near gate 10. Thank you for your patience."
)

MULTITASK = (
    "Many people believe they are good at multitasking, for example, studying while checking messages. However, studies show "
    "that the brain does not really do two difficult tasks at the same time. Instead, it switches quickly between them, and "
    "every switch costs time and attention. As a result, a task can take up to forty percent longer, and people make more "
    "mistakes. My recommendation is to work in focused blocks of about twenty-five minutes with your phone in another room, "
    "and then take a five-minute break."
)

INTERNSHIP = (
    "Gulnara: Hello, this is Gulnara from TechSoft. Am I speaking to Arman? "
    "Arman: Yes, speaking. "
    "Gulnara: I'm calling about your application for the summer internship. We'd like to invite you to an interview. "
    "Arman: That's great news! When would it be? "
    "Gulnara: Next Thursday at eleven. It will take about an hour, and there will be a short programming task. "
    "Arman: Thursday morning is fine. Should I bring anything? "
    "Gulnara: Just your laptop and a copy of your diploma. Our office is on the fifth floor of the City Tower business centre."
)

listening_q += [
    q(0, "What is Asel's room number?", ["312", "213", "302", "320"], listen=DORM),
    q(0, "Where is the laundry?", ["In the basement", "On the third floor", "Next to the kitchen", "In another building"], listen=DORM),
    q(0, "By what time must guests leave the building?", ["10 p.m.", "9 p.m.", "11 p.m.", "Midnight"], listen=DORM),
    q(0, "When is the first payment due?", ["By the fifth of September", "By the first of September",
                                            "By the fifteenth of September", "At the end of the term"], listen=DORM),
    q(0, "Why has the flight been delayed?", ["Because of bad weather in Istanbul", "Because of a technical problem",
                                              "Because the crew is late", "Because of a strike"], listen=AIRPORT),
    q(0, "What is the new departure time?", ["19:45", "18:20", "19:05", "18:45"], listen=AIRPORT),
    q(0, "From which gate will boarding begin?", ["Gate 14", "Gate 9", "Gate 10", "Gate 4"], listen=AIRPORT),
    q(0, "Where can passengers get meal vouchers?", ["At the information desk near gate 10", "At gate 14",
                                                     "At the check-in counter", "On the plane"], listen=AIRPORT),
    q(0, "According to the speaker, what does the brain really do when we multitask?",
      ["It switches quickly between tasks", "It does two tasks at the same time",
       "It stops working for a few seconds", "It remembers both tasks better"], listen=MULTITASK),
    q(0, "How much longer can a task take because of multitasking?", ["Up to forty percent", "Up to twenty-five percent",
                                                                      "Twice as long", "Five minutes"], listen=MULTITASK),
    q(0, "How long should a focused block of work be?", ["About twenty-five minutes", "About forty minutes",
                                                         "Five minutes", "One hour"], listen=MULTITASK),
    q(0, "Where does the speaker recommend keeping your phone?", ["In another room", "On the desk",
                                                                  "In your pocket", "In your hand"], listen=MULTITASK),
    q(0, "Why is Gulnara calling Arman?", ["To invite him to an interview", "To offer him a job immediately",
                                           "To cancel the internship", "To ask about his grades"], listen=INTERNSHIP),
    q(0, "When is the interview?", ["Next Thursday at eleven", "Next Tuesday at eleven",
                                    "Next Thursday at one", "Tomorrow morning"], listen=INTERNSHIP),
    q(0, "What will the interview include?", ["A short programming task", "A group discussion", "An English test", "A presentation"], listen=INTERNSHIP),
    q(0, "What should Arman bring?", ["His laptop and a copy of his diploma", "Only his passport",
                                      "Nothing", "A printed CV"], listen=INTERNSHIP),
]

# ---------------- english-4: лексика ----------------

vocab_sections = [
    section(
        "Collocations: make, do, take, have", "lesson",
        T(["Глагол", "С чем сочетается"],
          ["make", "a decision, a mistake, progress, money, a plan, an effort, a phone call"],
          ["do", "homework, research, business, your best, the shopping, an exercise"],
          ["take", "an exam, a photo, a break, part in, a risk, notes"],
          ["have", "a meeting, a rest, breakfast, a look, fun, a problem"]),
        P("Правило «make — создаём результат, do — выполняем действие» помогает, но collocations лучше запоминать целиком."),
    ),
    section(
        "Предлоги после слов", "lesson",
        T(["Слово", "Предлог", "Пример"],
          ["interested", "in", "She is interested in data science."],
          ["depend", "on", "It depends on the weather."],
          ["good / bad", "at", "He is good at maths."],
          ["afraid", "of", "I'm afraid of dogs."],
          ["responsible", "for", "Who is responsible for this project?"],
          ["different", "from", "This is different from what I expected."],
          ["listen", "to", "Listen to me carefully."]),
    ),
    section(
        "Слова, которые путают", "lesson",
        T(["Пара", "Разница"],
          ["affect / effect", "affect — глагол (влиять), effect — существительное (эффект)"],
          ["borrow / lend", "borrow — брать в долг, lend — давать в долг"],
          ["say / tell", "say something, tell somebody something"],
          ["rise / raise", "rise — подниматься (само), raise — поднимать (что-то)"],
          ["economic / economical", "economic — экономический, economical — экономный"],
          ["actually / currently", "actually — на самом деле, currently — в настоящее время"]),
    ),
    section(
        "Синонимы и phrasal verbs", "lesson",
        T(["Слово", "Синоним"],
          ["essential", "necessary, vital"],
          ["increase", "rise, grow"],
          ["obtain", "get, receive"],
          ["purpose", "aim, goal"],
          ["frequently", "often"]),
        T(["Phrasal verb", "Значение"],
          ["carry out", "выполнять, проводить (research)"],
          ["come up with", "придумать (идею)"],
          ["look forward to", "ждать с нетерпением (+ -ing)"],
          ["set up", "основать, создать"],
          ["run out of", "закончиться (запас)"]),
    ),
    section(
        "Шпаргалка", "cheatsheet",
        L("make a decision / a mistake; do homework / research; take an exam; have a meeting.",
          "interested **in**, depend **on**, good **at**, responsible **for**, different **from**.",
          "affect (v) / effect (n); borrow (взять) / lend (дать).",
          "look forward to **+ -ing**: I look forward to hearing from you."),
    ),
]

vocab_q = [
    c(0, "I need to ___ a decision before Friday.", ["make", "do", "take", "have"]),
    c(0, "Have you ___ your homework yet?", ["done", "made", "taken", "had"]),
    c(0, "She is going to ___ an exam in December.", ["take", "make", "do", "have"]),
    c(0, "Let's ___ a short break.", ["take", "make", "do", "say"]),
    c(0, "He ___ a lot of progress in English this year.", ["made", "did", "took", "had"]),
    c(0, "The scientists ___ research on climate change.", ["did", "made", "took", "had"]),
    c(1, "Are you interested ___ programming?", ["in", "on", "at", "for"]),
    c(1, "The price depends ___ the size.", ["on", "of", "from", "in"]),
    c(1, "My sister is very good ___ chess.", ["at", "in", "on", "with"]),
    c(1, "Who is responsible ___ the budget?", ["for", "of", "to", "at"]),
    c(1, "Her opinion is different ___ mine.", ["from", "of", "with", "at"]),
    c(1, "Please listen ___ the instructions.", ["to", "at", "for", "on"]),
    c(2, "Stress can ___ your sleep.", ["affect", "effect", "effort", "afford"]),
    c(2, "Can I ___ your pen for a minute?", ["borrow", "lend", "give", "take off"]),
    c(2, "Could you ___ me the way to the station?", ["tell", "say", "speak", "talk"]),
    c(2, "Prices ___ every year.", ["rise", "raise", "arise", "lift"]),
    c(2, "The government announced new ___ reforms.", ["economic", "economical", "economy", "economist"]),
    c(2, "The new medicine had a positive ___ on patients.", ["effect", "affect", "effort", "affair"]),
    q(3, "Choose the word closest in meaning to «obtain».", ["get", "lose", "offer", "build"]),
    q(3, "Choose the word closest in meaning to «purpose».", ["aim", "result", "method", "price"]),
    q(3, "Choose the word closest in meaning to «frequently».", ["often", "rarely", "quickly", "never"]),
    c(3, "The team ___ an excellent idea for the project.", ["came up with", "ran out of", "looked forward to", "set off"]),
    c(3, "We have ___ milk. Can you buy some?", ["run out of", "come up with", "carried out", "set up"]),
    c(3, "I look forward to ___ from you.", ["hearing", "hear", "heard", "be hearing"]),
    c(3, "They ___ a small company in 2020.", ["set up", "ran out", "came across", "looked after"]),
    c(3, "The experiment was ___ by a team of students.", ["carried out", "run out", "set off", "given up"]),
]

# дописано к зимнему КТ 2026
vocab_q += [
    c(0, "Don't worry if you ___ a mistake. Everyone does.", ["make", "do", "take", "have"]),
    c(0, "Could you ___ me a favour?", ["do", "make", "take", "give"]),
    c(0, "We need to ___ a closer look at the data.", ["take", "make", "do", "get"]),
    c(0, "Many students ___ part in the competition.", ["took", "made", "did", "had"]),
    c(0, "I always ___ my best in exams.", ["do", "make", "take", "have"]),
    c(1, "She is married ___ a doctor.", ["to", "with", "for", "on"]),
    c(1, "I'm not very familiar ___ this software.", ["with", "to", "at", "of"]),
    c(1, "He apologised ___ being late.", ["for", "of", "on", "with"]),
    c(1, "The book consists ___ ten chapters.", ["of", "from", "in", "with"]),
    c(1, "Are you aware ___ the risks?", ["of", "for", "on", "at"]),
    c(2, "Could you ___ me some money until Friday?", ["lend", "borrow", "owe", "rent"]),
    c(2, "Please ___ your hand if you know the answer.", ["raise", "rise", "arise", "grow"]),
    c(2, "This car is very ___: it uses little fuel.", ["economical", "economic", "economy", "economics"]),
    c(2, "She ___ that she was tired.", ["said", "told", "spoke", "talked"]),
    c(2, "___, I don't like coffee — I only drink tea.", ["Actually", "Currently", "Recently", "Eventually"]),
    q(3, "Choose the word closest in meaning to «significant».", ["important", "small", "similar", "silent"]),
    q(3, "Choose the word closest in meaning to «require».", ["need", "refuse", "repeat", "rent"]),
    q(3, "Choose the word closest in meaning to «approximately».", ["about", "exactly", "finally", "rapidly"]),
    q(3, "Choose the word opposite in meaning to «increase».", ["decrease", "grow", "rise", "expand"]),
    c(3, "Who will ___ the children while you are at work?", ["look after", "look for", "look forward to", "look up"]),
    c(3, "I can't ___ that noise any longer!", ["put up with", "put off", "come up with", "turn up"]),
    c(3, "She ___ an old friend at the supermarket yesterday.", ["came across", "came up with", "ran out of", "carried out"]),
]

# ---------------- english-5: грамматика 2 ----------------

grammar2_sections = [
    section(
        "Степени сравнения", "lesson",
        T(["Прилагательное", "Сравнительная", "Превосходная"],
          ["короткое: cheap, big, easy", "cheaper, bigger, easier", "the cheapest, the biggest, the easiest"],
          ["длинное: difficult, expensive", "more difficult", "the most difficult"],
          ["исключения: good, bad, far", "better, worse, further/farther", "the best, the worst, the furthest"]),
        L("Сравнение двух: `than` — `Astana is colder than Almaty.`",
          "Равенство: `as … as`, отрицание `not as … as` — `Today is not as cold as yesterday.`",
          "Усиление: `much / far / a lot` + сравнительная — `much better`, не `very better`.",
          "«Чем больше…, тем…»: `The more you read, the better you write.`"),
    ),
    section(
        "Герундий и инфинитив", "lesson",
        T(["После чего", "Форма", "Примеры"],
          ["enjoy, mind, avoid, finish, keep, suggest, give up", "V-ing", "I enjoy reading. Would you mind waiting?"],
          ["want, decide, hope, promise, plan, agree, refuse", "to + V", "She decided to leave."],
          ["предлог (at, of, about, without…)", "V-ing", "good at solving, without saying"],
          ["It's no use / It's worth / can't help", "V-ing", "It's worth trying."]),
        P("Смысл меняется: `stop doing` — перестать делать; `stop to do` — остановиться, чтобы сделать. "
          "`remember doing` — помнить, что сделал; `remember to do` — не забыть сделать."),
    ),
    section(
        "Косвенная речь", "lesson",
        T(["Прямая речь", "Косвенная (после said / told)"],
          ["Present Simple: «I am tired»", "Past Simple: she said (that) she was tired"],
          ["Present Perfect / Past Simple", "Past Perfect: she said she had finished"],
          ["will / can", "would / could"],
          ["tomorrow, here, this", "the next day, there, that"]),
        L("`say` — без дополнения: `He said that…`; `tell` — с дополнением: `He told me that…`.",
          "Вопрос становится прямым порядком слов: `She asked where I lived` (не `where did I live`).",
          "Вопрос «да / нет» — через `if / whether`: `He asked if I liked jazz.`",
          "Просьба и приказ — инфинитив: `told us (not) to be late`."),
    ),
    section(
        "Относительные придаточные", "lesson",
        T(["Слово", "Для чего", "Пример"],
          ["who", "люди", "The woman who lives next door…"],
          ["which", "предметы, животные", "The laptop which I bought…"],
          ["that", "люди и предметы (не после запятой)", "The book that I told you about…"],
          ["whose", "чей", "The man whose car was stolen…"],
          ["where / when", "место / время", "the café where we met, the day when we arrived"]),
        P("Если придаточное в запятых (дополнительная информация), `that` нельзя: `My brother, who lives in Almaty, …`."),
    ),
    section(
        "Quantifiers: much, many, few, little", "lesson",
        T(["Исчисляемые", "Неисчисляемые", "Смысл"],
          ["many", "much", "много (чаще в вопросах и отрицаниях)"],
          ["a few", "a little", "немного, но достаточно"],
          ["few", "little", "мало, почти нет"],
          ["a lot of / plenty of", "a lot of / plenty of", "много (в утверждениях)"]),
        L("`some` — в утверждениях, `any` — в вопросах и отрицаниях: `There isn't any sugar.`",
          "`every / each` + единственное число: `Every student has a laptop.`"),
    ),
    section(
        "Времена: смешанная практика", "lesson",
        L("Есть законченное время в прошлом (yesterday, in 2022, ago) — **Past Simple**; результат или опыт без времени (ever, so far, already) — **Present Perfect**.",
          "Действие раньше другого прошлого действия — **Past Perfect**: `When I arrived, the train had left.`",
          "Длится до сейчас — **Present Perfect Continuous**: `I've been waiting for two hours.`",
          "Будущее: `will` — решение в момент речи и прогноз; `be going to` — план или признаки; Present Continuous — договорённость.",
          "К моменту в будущем — **Future Perfect**: `By next year she will have finished.`"),
        Q("Подробная теория по временам — в теме «Времена глагола (Tenses)»."),
    ),
    section(
        "Шпаргалка", "cheatsheet",
        L("cheap → cheaper → the cheapest; difficult → more difficult → the most difficult; good → better → the best.",
          "enjoy / mind / avoid + V-ing; want / decide / promise + to V.",
          "Косвенная речь: время на шаг назад, said (that) / told me (that), прямой порядок слов в вопросе.",
          "who — люди, which — предметы, whose — чей, where — место; после запятой без that.",
          "much / little — неисчисляемые, many / few — исчисляемые; a few / a little — «немного, но есть»."),
    ),
]

grammar2_q = [
    c(0, "This exam was ___ than the last one.", ["easier", "more easy", "easiest", "the easiest"]),
    c(0, "Mount Everest is ___ mountain in the world.", ["the highest", "higher", "the most high", "highest"]),
    c(0, "My new laptop is much ___ than my old one.", ["better", "more good", "best", "gooder"]),
    c(0, "Today is not as cold ___ yesterday.", ["as", "than", "so", "like"]),
    c(0, "This is ___ film I have ever seen.", ["the worst", "the baddest", "worse", "the most bad"]),
    c(0, "The ___ you practise, the better you get.", ["more", "most", "much", "many"]),
    c(0, "For most people, learning Chinese is ___ than learning Spanish.", ["more difficult", "difficulter", "the most difficult", "most difficult"]),
    c(0, "Could you speak a bit ___? I can't hear you.", ["louder", "more loud", "loudest", "the loudest"]),
    c(1, "I enjoy ___ in the mountains.", ["walking", "to walk", "walk", "walked"]),
    c(1, "She decided ___ medicine.", ["to study", "studying", "study", "studied"]),
    c(1, "Would you mind ___ the door?", ["closing", "to close", "close", "closed"]),
    c(1, "He promised ___ me with the project.", ["to help", "helping", "help", "helped"]),
    c(1, "We stopped ___ a coffee on the way to work. (остановились, чтобы выпить)", ["to have", "having", "have", "had"]),
    c(1, "I've stopped ___ — it's bad for my health. (бросил)", ["smoking", "to smoke", "smoke", "smoked"]),
    c(1, "She is good at ___ problems.", ["solving", "to solve", "solve", "solved"]),
    c(1, "They want ___ a house near the sea.", ["to buy", "buying", "buy", "bought"]),
    c(1, "It's no use ___ about it now.", ["worrying", "to worry", "worry", "worried"]),
    c(2, "She said, «I am tired». → She said that she ___ tired.", ["was", "be", "has been", "will be"]),
    c(2, "«I will call you tomorrow», he said. → He said that he ___ me the next day.", ["would call", "will call", "calls", "called"]),
    c(2, "He ___ me that he had lost his keys.", ["told", "said", "spoke", "talked"]),
    c(2, "«Where do you live?» she asked. → She asked me where ___.", ["I lived", "did I live", "do I live", "lived I"]),
    c(2, "«Do you like jazz?» he asked. → He asked me ___ jazz.", ["if I liked", "do I like", "did I like", "that I liked"]),
    c(2, "«I have finished the report», she said. → She said she ___ the report.", ["had finished", "has finished", "finishes", "was finishing"]),
    c(2, "«Don't be late», the teacher said. → The teacher told us ___ late.", ["not to be", "don't be", "not be", "to not being"]),
    c(2, "«I can swim», Tom said. → Tom said he ___ swim.", ["could", "can't", "must", "would can"]),
    c(3, "The woman ___ lives next door is a doctor.", ["who", "which", "whose", "where"]),
    c(3, "This is the book ___ I told you about.", ["that", "who", "whose", "where"]),
    c(3, "That's the man ___ car was stolen.", ["whose", "who", "which", "whom"]),
    c(3, "This is the café ___ we first met.", ["where", "which", "who", "whose"]),
    c(3, "I remember the day ___ we arrived in Astana.", ["when", "which", "who", "whose"]),
    c(3, "The laptop ___ I bought last week has already broken.", ["which", "who", "whose", "where"]),
    c(3, "Students ___ attend all classes usually get better results.", ["who", "which", "whose", "what"]),
    q(3, "Choose the correct sentence.", ["My brother, who lives in Almaty, is an engineer.",
                                         "My brother, that lives in Almaty, is an engineer.",
                                         "My brother, which lives in Almaty, is an engineer.",
                                         "My brother, whose lives in Almaty, is an engineer."]),
    c(4, "How ___ money do you need?", ["much", "many", "few", "a few"]),
    c(4, "How ___ students are there in your group?", ["many", "much", "little", "a little"]),
    c(4, "There is ___ milk left. We need to buy some.", ["little", "few", "a few", "many"]),
    c(4, "I have ___ friends in this city, so I'm never lonely.", ["a few", "few", "a little", "little"]),
    c(4, "There isn't ___ sugar in the cupboard.", ["any", "some", "no", "many"]),
    c(4, "___ student in the class has a laptop.", ["Every", "All", "Many", "Few"]),
    c(4, "We have ___ time, so let's not hurry.", ["plenty of", "many", "a few", "few"]),
    c(4, "Very ___ people came to the meeting because of the snow.", ["few", "little", "much", "a little"]),
    c(5, "I ___ to Paris three times so far.", ["have been", "went", "was", "am going"]),
    c(5, "She ___ her degree in 2022.", ["got", "has got", "has been getting", "gets"]),
    c(5, "When I arrived at the station, the train ___.", ["had already left", "has already left", "already leaves", "is leaving"]),
    c(5, "Look at those dark clouds! It ___ rain.", ["is going to", "will have", "rains", "is raining"]),
    c(5, "I ___ my friends tonight — we booked a table for eight.", ["am meeting", "meet", "will have met", "met"]),
    c(5, "I've been waiting for you ___ two hours!", ["for", "since", "during", "ago"]),
    c(5, "By the end of next year, she ___ her master's degree.", ["will have finished", "finishes", "has finished", "finished"]),
    c(5, "While I ___ dinner, the phone rang.", ["was cooking", "cooked", "have cooked", "am cooking"]),
    c(5, "He ___ English for five years and still studies every day.", ["has been learning", "learnt", "is learning", "learns"]),
]

# ---------------- дописано к летнему КТ 2027: грамматика ----------------

grammar_q += [
    c(0, "Could you pass me ___ salt, please?", ["the", "a", "an", "—"]),
    c(0, "She plays ___ piano beautifully.", ["the", "a", "an", "—"]),
    c(0, "I saw ___ interesting film yesterday. ___ film was about space.", ["an … The", "a … The", "the … A", "an … A"]),
    c(0, "___ life is full of surprises.", ["—", "The", "A", "An"]),
    c(0, "He is ___ best student in our group.", ["the", "a", "an", "—"]),
    c(0, "They travelled to ___ United Kingdom last summer.", ["the", "a", "an", "—"]),
    c(0, "It takes me ___ hour to get to work.", ["an", "a", "the", "—"]),
    c(1, "I'll see you ___ Friday morning.", ["on", "in", "at", "by"]),
    c(1, "She was born ___ 1999.", ["in", "on", "at", "since"]),
    c(1, "There is a picture ___ the wall above the sofa.", ["on", "in", "at", "into"]),
    c(1, "We met ___ the bus stop near the university.", ["at", "on", "in", "to"]),
    c(1, "The shop is closed ___ night.", ["at", "in", "on", "by"]),
    c(1, "He lives ___ the third floor.", ["on", "in", "at", "to"]),
    c(1, "Please submit the essay ___ Monday at the latest.", ["by", "until", "since", "during"]),
    c(2, "You ___ be hungry after such a long walk. Here's a sandwich.", ["must", "can't", "mustn't", "needn't"]),
    c(2, "He ___ be at home — I saw him at the gym five minutes ago.", ["can't", "must", "should", "has to"]),
    c(2, "___ I open the window? It's very hot in here.", ["May", "Would", "Do", "Ought"]),
    c(2, "When I was a child, I ___ climb trees very well.", ["could", "can", "may", "must"]),
    c(2, "In many countries you ___ wear a seat belt. It's the law.", ["have to", "may", "could", "might"]),
    c(2, "Take an umbrella. It ___ rain later.", ["might", "must", "has to", "should to"]),
    c(2, "You ___ have told me earlier! Now it's too late.", ["should", "must", "can", "would"]),
    c(3, "If you mix red and white, you ___ pink.", ["get", "would get", "got", "will have got"]),
    c(3, "If I see Aidar, I ___ him your message.", ["will give", "would give", "gave", "would have given"]),
    c(3, "If I ___ you, I would accept the offer.", ["were", "am", "will be", "had"]),
    c(3, "If we had left earlier, we ___ the train.", ["wouldn't have missed", "won't miss", "didn't miss", "wouldn't miss"]),
    c(3, "Unless you hurry, you ___ late.", ["will be", "would be", "are", "were"]),
    c(3, "If he ___ more money, he would buy a car.", ["had", "has", "will have", "would have"]),
    c(3, "I wish I ___ how to drive.", ["knew", "know", "will know", "am knowing"]),
    c(4, "A new hospital ___ in our district at the moment.", ["is being built", "is building", "builds", "has built"]),
    c(4, "The letter ___ yesterday.", ["was sent", "sent", "is sent", "has been sending"]),
    c(4, "All the tickets ___ already ___.", ["have … been sold", "have … sold", "are … selling", "were … sell"]),
    c(4, "This problem must ___ immediately.", ["be solved", "solve", "solved", "being solved"]),
    c(4, "The novel ___ into twenty languages so far.", ["has been translated", "was translating", "translated", "has translated"]),
    c(4, "Mobile phones ___ in the exam room.", ["are not allowed", "do not allow", "not allowed", "are not allowing"]),
    c(5, "The ___ of the new road took two years. (CONSTRUCT)", ["construction", "constructive", "constructed", "constructor"]),
    c(5, "He drove ___ and nobody was hurt. (CARE)", ["carefully", "careful", "careless", "care"]),
    c(5, "His story was completely ___. I didn't believe a word. (BELIEVE)", ["unbelievable", "believable", "disbelieve", "belief"]),
    c(5, "Lack of sleep can ___ your memory. (WEAK)", ["weaken", "weakness", "weakly", "weak"]),
    c(5, "There is a strong ___ between diet and health. (RELATE)", ["relationship", "relative", "relate", "relatively"]),
    c(5, "The instructions were very ___, so nobody understood them. (CLEAR)", ["unclear", "disclear", "inclear", "clearness"]),
    c(5, "Her ___ to work hard impressed the manager. (WILLING)", ["willingness", "willing", "willingly", "unwilling"]),
]

# ---------------- дописано к летнему КТ 2027: лексика ----------------

vocab_q += [
    c(0, "Could you ___ me a favour and close the door?", ["do", "make", "take", "have"]),
    c(0, "Everybody ___ mistakes when they learn a new language.", ["makes", "does", "takes", "has"]),
    c(0, "Our team ___ part in the international hackathon.", ["took", "made", "did", "had"]),
    c(0, "Let's ___ a look at the results together.", ["have", "make", "do", "get"]),
    c(0, "I always ___ notes during lectures.", ["take", "make", "do", "have"]),
    c(0, "You don't need to be perfect — just ___ your best.", ["do", "make", "take", "have"]),
    c(0, "It's late. We should ___ a taxi home.", ["take", "make", "do", "have"]),
    c(0, "She ___ a lot of money selling handmade jewellery.", ["made", "did", "took", "had"]),
    c(1, "I'm not very good ___ remembering names.", ["at", "in", "on", "for"]),
    c(1, "Thank you ___ your help.", ["for", "of", "about", "to"]),
    c(1, "She is afraid ___ spiders.", ["of", "from", "about", "with"]),
    c(1, "This bag belongs ___ my sister.", ["to", "for", "with", "of"]),
    c(1, "She insisted ___ paying for dinner.", ["on", "in", "for", "at"]),
    c(1, "I'm looking forward ___ seeing you.", ["to", "for", "at", "on"]),
    c(1, "Our success depends ___ teamwork.", ["on", "from", "of", "at"]),
    c(1, "Kazakhstan is famous ___ its wide steppes.", ["for", "of", "with", "by"]),
    c(2, "Can you ___ me your notes? I'll return them tomorrow.", ["lend", "borrow", "give back", "rent"]),
    c(2, "Could I ___ your pen for a minute?", ["borrow", "lend", "take off", "keep"]),
    c(2, "Please ___ me to buy some bread.", ["remind", "remember", "memorise", "recall"]),
    c(2, "The teacher ___ us to bring our ID cards.", ["told", "said", "spoke", "talked"]),
    c(2, "Prices ___ sharply last year.", ["rose", "raised", "arose", "risen"]),
    c(2, "He ___ his hand to ask a question.", ["raised", "rose", "rised", "arose"]),
    c(2, "I'm ___ in this book — it's really ___.", ["interested … interesting", "interesting … interested", "interested … interested", "interesting … interesting"]),
    c(2, "The ___ effect of the medicine was a headache.", ["side", "beside", "aside", "inside"]),
    c(2, "We had to ___ the football match because of the storm.", ["cancel", "delete", "remove", "erase"]),
    c(3, "Choose the synonym of «rapid».", ["fast", "slow", "heavy", "rare"]),
    c(3, "Choose the synonym of «purchase».", ["buy", "sell", "borrow", "return"]),
    c(3, "Choose the antonym of «ancient».", ["modern", "old", "historic", "classical"]),
    c(3, "Choose the synonym of «obtain».", ["get", "lose", "refuse", "offer"]),
    c(3, "The plane ___ at 6 a.m., so we got up at 3.", ["took off", "took up", "took over", "took after"]),
    c(3, "She ___ her mother: they have the same eyes and smile.", ["takes after", "takes off", "looks for", "gets over"]),
    c(3, "It took him a month to ___ the flu.", ["get over", "get on", "get up", "get off"]),
    c(3, "Can you ___ the children while I'm at the shop?", ["look after", "look for", "look up", "look into"]),
    c(3, "If you don't know a word, ___ it ___ in a dictionary.", ["look … up", "look … after", "look … for", "look … into"]),
    c(3, "We've ___ milk. Can you buy some?", ["run out of", "run into", "run over", "run after"]),
    c(3, "The police are ___ the cause of the fire.", ["looking into", "looking after", "looking forward", "looking up"]),
    c(3, "Choose the antonym of «generous».", ["mean", "kind", "polite", "rich"]),
]

# ---------------- дописано к летнему КТ 2027: грамматика 2 и времена ----------------

grammar2_q += [
    c(0, "This exam was ___ than I expected.", ["easier", "more easy", "easyer", "the easiest"]),
    c(0, "Astana is one of ___ cities in the world in winter.", ["the coldest", "colder", "the most cold", "coldest"]),
    c(0, "My English is getting ___ every day.", ["better", "gooder", "more good", "best"]),
    c(0, "This is ___ book I have ever read.", ["the most boring", "the boringest", "more boring", "most boring"]),
    c(0, "The more you practise, ___ you become.", ["the more confident", "more confident", "the most confident", "the confidenter"]),
    c(0, "He isn't as tall ___ his brother.", ["as", "than", "like", "so"]),
    c(0, "Today is ___ hotter than yesterday.", ["much", "very", "more", "most"]),
    c(1, "She avoided ___ the question.", ["answering", "to answer", "answer", "answered"]),
    c(1, "She decided ___ a new laptop.", ["to buy", "buying", "buy", "bought"]),
    c(1, "Would you mind ___ the window?", ["closing", "to close", "close", "closed"]),
    c(1, "I'm thinking of ___ abroad next year.", ["studying", "to study", "study", "studied"]),
    c(1, "They promised ___ us on time.", ["to pay", "paying", "pay", "paid"]),
    c(1, "He stopped ___ two years ago and feels much healthier.", ["smoking", "to smoke", "smoke", "smoked"]),
    c(1, "I'm used to ___ up early.", ["getting", "get", "got", "to get"]),
    c(1, "Remember ___ the door when you leave.", ["to lock", "locking", "lock", "locked"]),
    c(2, "«I'm leaving tomorrow», she said. → She said she was leaving ___.", ["the next day", "tomorrow", "yesterday", "the day before"]),
    c(2, "«We saw the film», they said. → They said they ___ the film.", ["had seen", "have seen", "see", "are seeing"]),
    c(2, "«Can you help me?» he asked. → He asked if I ___ help him.", ["could", "can", "will", "must"]),
    c(2, "«Please sit down», the doctor said. → The doctor asked me ___ down.", ["to sit", "sit", "sitting", "that I sit"]),
    c(2, "«What time is it?» he asked. → He asked what time ___.", ["it was", "was it", "is it", "it is being"]),
    c(2, "She ___ that she would be late.", ["said", "told", "spoke", "asked"]),
    c(3, "The girl ___ won the competition is my cousin.", ["who", "which", "whose", "where"]),
    c(3, "Is this the bus ___ goes to the airport?", ["that", "who", "where", "whose"]),
    c(3, "I know a woman ___ son plays for the national team.", ["whose", "who", "which", "whom"]),
    c(3, "Almaty, ___ is the largest city in Kazakhstan, lies near the mountains.", ["which", "that", "where", "who"]),
    c(3, "2020 was the year ___ everything changed.", ["when", "which", "where", "who"]),
    c(3, "This is the hotel ___ we stayed last summer.", ["where", "which", "who", "when"]),
    c(4, "There are only ___ seats left — hurry up!", ["a few", "a little", "much", "little"]),
    c(4, "Would you like ___ more tea?", ["some", "any", "many", "few"]),
    c(4, "We don't have ___ questions.", ["any", "some", "no", "a little"]),
    c(4, "___ of my friends can come — they are all busy.", ["None", "Any", "Some", "All"]),
    c(4, "I have ___ free time this week, so I can't help you.", ["little", "few", "a few", "many"]),
    c(4, "There were too ___ people in the room.", ["many", "much", "little", "a little"]),
    c(5, "The Earth ___ around the Sun.", ["goes", "is going", "went", "has gone"]),
    c(5, "Listen! Someone ___ at the door.", ["is knocking", "knocks", "knocked", "has knocked"]),
    c(5, "I ___ this phone since 2023.", ["have had", "had", "have", "am having"]),
    c(5, "She usually ___ to work by bus.", ["goes", "is going", "has gone", "go"]),
    c(5, "What ___ you ___ at 8 o'clock last night?", ["were … doing", "did … do", "have … done", "are … doing"]),
    c(5, "We ___ in Shymkent for ten years before we moved to Astana.", ["had lived", "have lived", "live", "are living"]),
    c(5, "I ___ my keys! I can't open the door.", ["have lost", "was losing", "had lost", "lose"]),
    c(5, "He ___ the report yesterday evening.", ["finished", "has finished", "finishes", "is finishing"]),
    c(5, "This time next week we ___ on the beach.", ["will be lying", "lie", "are lying", "will have lain"]),
    c(5, "She ___ since the morning, so she is very tired.", ["has been working", "works", "worked", "is working"]),
    c(5, "The film ___ by the time we got to the cinema.", ["had started", "has started", "starts", "was starting"]),
    c(5, "I don't think the price ___ next year.", ["will go down", "goes down", "had gone down", "went down"]),
    c(5, "Don't call me at nine — I ___ my English lesson.", ["will be having", "have been having", "had", "have had"]),
    c(5, "My sister ___ two books so far.", ["has written", "wrote", "writes", "had written"]),
    c(5, "Where ___ you go on holiday last year?", ["did", "have", "were", "do"]),
    c(5, "He ___ TV when the lights went out.", ["was watching", "watched", "has watched", "watches"]),
    c(5, "I ___ to Turkestan, but I would like to go there one day.", ["have never been", "never went", "had never been", "was never"]),
    c(5, "By the time you arrive, I ___ dinner.", ["will have cooked", "cook", "am cooking", "cooked"]),
    c(5, "Our flight ___ at 6:40 tomorrow morning, according to the timetable.", ["leaves", "is leaving to", "left", "has left"]),
    c(5, "How long ___ you ___ English?", ["have … been studying", "are … studying", "did … study", "do … study"]),
    c(5, "I ___ him since we left school.", ["haven't seen", "didn't see", "don't see", "wasn't seeing"]),
    c(5, "When she was young, she ___ play the violin every day.", ["used to", "use to", "was used to", "is used to"]),
    c(5, "Look! Somebody ___ my car!", ["has scratched", "scratches", "is scratched", "had scratched"]),
    c(5, "Prices ___ steadily over the last five years.", ["have been rising", "rose", "are rising", "had risen"]),
]

# ---------------- дописано к летнему КТ 2027: чтение (длинные тексты) ----------------

SLEEP = (
    "For many students, the night before an exam means coffee, notes and very little sleep. Recent research, "
    "however, suggests that this strategy often does more harm than good.\n\n"
    "During sleep, the brain does not simply rest. It replays and organises the information collected during the "
    "day, moving important memories from short-term to long-term storage. In one experiment, two groups of "
    "students learned the same list of words in the evening. The first group slept for eight hours, while the "
    "second group stayed awake all night. The next morning, the students who had slept remembered almost 40 "
    "percent more words.\n\n"
    "Lack of sleep also affects attention. Tired students read more slowly, make more careless mistakes and find it "
    "harder to solve problems that require several steps. Interestingly, many of them do not notice these effects "
    "and believe they are working as well as usual.\n\n"
    "Scientists do not say that students should never study late. Their advice is to plan revision over several "
    "weeks, so that the last evening can be used for a short review rather than for learning new material."
)

GREEN = (
    "In the past ten years, rooftop gardens have appeared on schools, offices and shopping centres in many large "
    "cities. At first they were seen mainly as a decoration, but city planners now value them for practical reasons.\n\n"
    "A green roof works like a natural blanket. In summer, plants and soil absorb sunlight and keep the building "
    "cooler, which reduces the need for air conditioning. In winter, the same layer helps to keep heat inside. "
    "Green roofs also hold rainwater. After heavy rain, they release the water slowly, so city drains are less "
    "likely to overflow.\n\n"
    "There are, of course, disadvantages. A green roof is heavier than an ordinary one, so older buildings often "
    "need to be strengthened first. Building one costs more at the beginning, and the plants require regular care. "
    "For this reason, some owners give up after a few years.\n\n"
    "Supporters argue that the long-term savings on energy and repairs make green roofs worth the investment. "
    "Several cities now offer tax discounts to owners who build them."
)

SILK = (
    "The Great Silk Road was not a single road but a network of routes that connected China with Central Asia, "
    "Persia and the Mediterranean. It was used for more than fifteen hundred years, from about the second century "
    "BC.\n\n"
    "Although the route is named after silk, traders carried many other goods: spices, glass, paper, horses and "
    "precious metals. Perhaps more important than the goods were the ideas that travelled with them. Religions, "
    "scientific knowledge, music and new technologies such as papermaking spread from one region to another.\n\n"
    "Several cities on the territory of modern Kazakhstan grew rich thanks to this trade. Otrar and Taraz, for "
    "example, offered caravans a place to rest, exchange goods and pay taxes. Archaeologists have found coins from "
    "distant countries in these towns, which shows how international they once were.\n\n"
    "The importance of the Silk Road began to decline in the fifteenth century, when European sailors found sea "
    "routes to Asia. Ships could carry more goods at a lower cost and with fewer dangers than caravans."
)

REMOTE = (
    "Before 2020, working from home was a privilege enjoyed by only a small number of employees. Today, many "
    "companies offer some form of remote or hybrid work, in which people spend part of the week in the office.\n\n"
    "Employees mention several benefits. They save time and money on travel, and many say they can concentrate "
    "better without the noise of an open-plan office. Parents in particular value the chance to organise their day "
    "more flexibly.\n\n"
    "Managers have mixed feelings. Some report that productivity has stayed the same or even increased. Others "
    "worry that new employees learn more slowly when they cannot watch experienced colleagues at work, and that "
    "teams become less creative when people rarely meet in person.\n\n"
    "Most experts agree that there is no single right answer. The best model depends on the type of work: tasks "
    "that need deep concentration suit home, while brainstorming and training often work better face to face."
)

ARAL = (
    "The Aral Sea, on the border between Kazakhstan and Uzbekistan, was once the fourth largest lake in the world. "
    "In the 1960s, the rivers that fed it were redirected to water cotton and rice fields, and the sea began to "
    "shrink rapidly. By the 2000s it had split into several smaller lakes.\n\n"
    "The consequences were serious. Fishing towns found themselves many kilometres from the water, and thousands "
    "of people lost their jobs. Winds carried salt and dust from the dry sea bed across the region, which harmed "
    "both farmland and people's health.\n\n"
    "In 2005, Kazakhstan completed the Kokaral Dam, which separates the northern part of the sea from the southern "
    "part. As a result, the water level in the North Aral Sea has risen, the water has become less salty and fish "
    "have returned. Some fishermen have gone back to work.\n\n"
    "The southern part, however, continues to dry out, and scientists believe it is unlikely to recover fully. The "
    "story of the Aral Sea is now often used as an example of how human decisions can change an environment, for "
    "better and for worse."
)

reading_q += [
    q(0, "What is the main idea of the text?",
      ["Sleep helps students learn, so revision should be planned in advance", "Coffee improves memory before exams",
       "Students should never study in the evening", "Tired students always notice their mistakes"], SLEEP),
    q(0, "According to the text, what does the brain do during sleep?",
      ["It organises information and moves it to long-term memory", "It completely stops working",
       "It deletes the words learned during the day", "It learns new material without effort"], SLEEP),
    q(0, "In the experiment, the students who slept…",
      ["remembered almost 40 percent more words", "remembered 40 words", "forgot almost all the words",
       "learned the words more slowly"], SLEEP),
    q(0, "What is surprising about tired students, according to the third paragraph?",
      ["Many of them do not realise that they work worse", "They read faster than usual",
       "They solve complex problems more easily", "They make fewer careless mistakes"], SLEEP),
    q(0, "What do scientists recommend for the last evening before an exam?",
      ["A short review of material learned earlier", "Learning as much new material as possible",
       "Not looking at notes at all", "Drinking coffee and studying all night"], SLEEP),
    q(0, "Which statement is NOT GIVEN in the text?",
      ["Students who drink coffee get lower marks", "Sleep affects memory",
       "Lack of sleep affects attention", "Revision should be spread over several weeks"], SLEEP),
    q(0, "Why do city planners value green roofs today?",
      ["For practical reasons such as saving energy and holding rainwater", "Only because they look beautiful",
       "Because they are cheaper to build than ordinary roofs", "Because they need no care"], GREEN),
    q(0, "The author compares a green roof to «a natural blanket» because it…",
      ["keeps the building cool in summer and warm in winter", "is soft to walk on",
       "covers the whole city", "is made of cloth"], GREEN),
    q(0, "How do green roofs help city drains?",
      ["They release rainwater slowly after heavy rain", "They clean the drains",
       "They stop all rain from falling on buildings", "They make the drains wider"], GREEN),
    q(0, "Why do older buildings often need to be strengthened?",
      ["Because a green roof is heavier than an ordinary one", "Because plants damage the walls",
       "Because of the tax discounts", "Because rainwater stays on the roof forever"], GREEN),
    q(0, "In the phrase «some owners give up after a few years», «give up» means…",
      ["stop trying", "build more", "give away", "start again"], GREEN),
    q(0, "What can be inferred about the author's attitude to green roofs?",
      ["It is balanced: the author describes both benefits and problems", "The author is strongly against them",
       "The author thinks they are only decorations", "The author has no information about them"], GREEN),
    q(0, "According to the text, the Great Silk Road was…",
      ["a network of trade routes", "one long road from China to Rome", "a sea route to Asia",
       "a road built in the fifteenth century"], SILK),
    q(0, "What does the author consider perhaps more important than the goods?",
      ["The ideas and knowledge that spread along the routes", "The silk itself",
       "The horses used by traders", "The taxes paid in cities"], SILK),
    q(0, "Why were Otrar and Taraz important?",
      ["Caravans rested, traded and paid taxes there", "They produced most of the world's silk",
       "They were capitals of China", "Ships stopped there"], SILK),
    q(0, "What do the coins found by archaeologists show?",
      ["That the towns had international connections", "That the towns were very poor",
       "That traders did not use money", "That the coins were made in Kazakhstan"], SILK),
    q(0, "Why did the Silk Road become less important?",
      ["Sea routes made trade cheaper and safer", "The cities were destroyed by an earthquake",
       "Silk stopped being popular", "Caravans became faster"], SILK),
    q(0, "Which statement is TRUE according to the text?",
      ["Papermaking spread along the Silk Road", "Only silk was carried along the routes",
       "The Silk Road was used for fifty years", "European sailors closed the land routes by force"], SILK),
    q(0, "What is hybrid work, according to the text?",
      ["Working partly at home and partly in the office", "Working two jobs at the same time",
       "Working only at night", "Working in an open-plan office"], REMOTE),
    q(0, "Which group especially values flexible organisation of the day?",
      ["Parents", "Managers", "New employees", "Experienced colleagues"], REMOTE),
    q(0, "What worries some managers about remote work?",
      ["New employees may learn more slowly", "Employees spend too much on travel",
       "Offices become too quiet", "Productivity always falls"], REMOTE),
    q(0, "In the phrase «Managers have mixed feelings», «mixed» means…",
      ["both positive and negative", "very angry", "completely happy", "confused about facts"], REMOTE),
    q(0, "According to experts, which tasks are better done face to face?",
      ["Brainstorming and training", "Tasks that need deep concentration", "Reading reports", "Answering emails"], REMOTE),
    q(0, "What is the author's conclusion?",
      ["The best work model depends on the type of tasks", "Everyone should work from home",
       "Offices should be closed", "Remote work does not work for anyone"], REMOTE),
    q(0, "Why did the Aral Sea begin to shrink?",
      ["The rivers that fed it were used to water fields", "The climate suddenly became much colder",
       "A dam was built in 1960", "Too many fish were caught"], ARAL),
    q(0, "What happened to fishing towns?",
      ["They ended up far from the water", "They moved to Uzbekistan",
       "They became rich from cotton", "They were flooded"], ARAL),
    q(0, "How did the dry sea bed affect the region?",
      ["Wind carried salt and dust that harmed land and health", "It became good farmland",
       "It attracted many tourists", "It made the rivers longer"], ARAL),
    q(0, "What was the result of the Kokaral Dam?",
      ["The North Aral Sea rose and fish returned", "The whole Aral Sea was restored",
       "The southern part became deeper", "The water became saltier"], ARAL),
    q(0, "What do scientists think about the southern part of the sea?",
      ["It will probably not recover fully", "It will be full again in ten years",
       "It is already less salty", "It was never part of the Aral Sea"], ARAL),
    q(0, "Why is the Aral Sea story often used as an example?",
      ["It shows how human decisions can change the environment", "It is the largest lake in the world",
       "It proves that dams are always harmful", "It shows how to grow cotton"], ARAL),
]

# ---------------- дописано к летнему КТ 2027: аудирование ----------------

HOSTEL = (
    "Receptionist: Good evening, Steppe Hostel. "
    "Dana: Hi. I'd like to book a bed for three nights, from the twelfth of July. "
    "Receptionist: Let me check. A bed in a six-person room is eight thousand tenge per night. "
    "A private room is fifteen thousand. "
    "Dana: The shared room is fine. Is breakfast included? "
    "Receptionist: Breakfast is included, but towels cost five hundred tenge extra. "
    "Dana: Okay. And how do I get there from the railway station? "
    "Receptionist: Take bus number 32 and get off at the Central Park stop. We are opposite the park entrance."
)

MUSEUM = (
    "Welcome to the National Museum. Before we begin, a few important notes. The tour will last about an hour and "
    "a half. We will start on the second floor with the gold collection and then go down to the history hall. "
    "Photos are allowed everywhere except in the gold collection, so please keep your cameras in your bags there. "
    "If you get lost, the meeting point is the information desk next to the main entrance. "
    "The museum café on the ground floor is open until six."
)

PROJECT = (
    "Aruzhan: Timur, have you finished your part of the presentation? "
    "Timur: Almost. I've done the slides about the market, but I still need the chart with the survey results. "
    "Aruzhan: I can make the chart if you send me the data tonight. "
    "Timur: That would be great. The problem is, the deadline was moved — it's on Thursday now, not Friday. "
    "Aruzhan: Thursday? Then let's meet on Wednesday afternoon and rehearse. "
    "Timur: Wednesday afternoon I have a lab. How about Wednesday morning, at ten, in the library? "
    "Aruzhan: Fine, see you there."
)

WEATHER = (
    "And now the weather for tomorrow. In the north of the country it will be cold and windy, with temperatures "
    "around minus fifteen during the day. Snow is expected in the evening, so drivers should be careful. "
    "In the capital, the morning will be cloudy, but the sky should clear by the afternoon. "
    "In the south it will be much milder, with temperatures up to plus five and a little rain in the mountains. "
    "The cold weather in the north will continue until the weekend."
)

ADVICE = (
    "Many students ask me how to prepare for a reading test. My first piece of advice is simple: read every day, "
    "even if only for fifteen minutes. Choose texts you find interesting — news, blogs or short stories — because "
    "you will read more if you enjoy it. Secondly, don't look up every unknown word. Try to guess the meaning from "
    "the context first, and check the dictionary only if the word appears again and again. "
    "Finally, practise with a timer. In a real exam, time is often the biggest problem, not the language itself."
)

LOST = (
    "Officer: Lost property office. How can I help? "
    "Man: I left my backpack on the train from Karaganda this morning. "
    "Officer: Which carriage were you in? "
    "Man: Carriage seven, I think. No, sorry, it was carriage nine. "
    "Officer: Can you describe the backpack? "
    "Man: It's dark blue with a red stripe. There's a laptop and a notebook inside. "
    "Officer: Just a moment… Yes, we have a blue backpack from carriage nine. You can collect it at window three. "
    "Please bring your passport."
)

listening_q += [
    q(0, "How many nights does Dana want to stay?", ["Three", "Two", "Six", "Twelve"], listen=HOSTEL),
    q(0, "How much will Dana pay per night for her bed?", ["8,000 tenge", "15,000 tenge", "500 tenge", "6,000 tenge"], listen=HOSTEL),
    q(0, "What costs extra at the hostel?", ["Towels", "Breakfast", "The bus", "Wi-Fi"], listen=HOSTEL),
    q(0, "Where is the hostel?", ["Opposite the park entrance", "Next to the railway station",
                                  "Inside the Central Park", "At the last stop of bus 32"], listen=HOSTEL),
    q(0, "How long will the tour last?", ["About an hour and a half", "About an hour", "About two hours", "Until six"], listen=MUSEUM),
    q(0, "Where does the tour start?", ["On the second floor", "In the history hall", "At the café", "At the information desk"], listen=MUSEUM),
    q(0, "Where are photos NOT allowed?", ["In the gold collection", "In the history hall", "In the café", "Anywhere in the museum"], listen=MUSEUM),
    q(0, "What should visitors do if they get lost?", ["Go to the information desk", "Wait in the café",
                                                       "Call the guide", "Return to the second floor"], listen=MUSEUM),
    q(0, "What does Timur still need to prepare?", ["A chart with survey results", "The slides about the market",
                                                    "The whole presentation", "A report for the lab"], listen=PROJECT),
    q(0, "When is the new deadline?", ["Thursday", "Friday", "Wednesday", "Monday"], listen=PROJECT),
    q(0, "Why can't Timur meet on Wednesday afternoon?", ["He has a lab", "He has to send the data",
                                                          "The library is closed", "He works on Wednesday"], listen=PROJECT),
    q(0, "Where and when will they meet?", ["In the library on Wednesday at ten", "In the library on Thursday at ten",
                                           "In the lab on Wednesday afternoon", "In a café on Friday morning"], listen=PROJECT),
    q(0, "What will the weather be like in the north tomorrow?", ["Cold and windy with evening snow", "Mild with rain",
                                                                 "Cloudy in the morning, clear later", "Warm and sunny"], listen=WEATHER),
    q(0, "What will happen in the capital in the afternoon?", ["The sky will clear", "It will snow",
                                                              "It will rain in the mountains", "It will get very windy"], listen=WEATHER),
    q(0, "What is the highest temperature mentioned for the south?", ["Plus five", "Minus fifteen", "Zero", "Plus fifteen"], listen=WEATHER),
    q(0, "How long will the cold weather in the north continue?", ["Until the weekend", "Only tomorrow",
                                                                  "For two weeks", "Until the evening"], listen=WEATHER),
    q(0, "How much should students read every day, according to the speaker?", ["At least fifteen minutes", "One hour",
                                                                                  "Fifty pages", "One book"], listen=ADVICE),
    q(0, "Why should students choose interesting texts?", ["They will read more if they enjoy it",
                                                           "Interesting texts are easier", "The exam uses only blogs",
                                                           "They contain fewer unknown words"], listen=ADVICE),
    q(0, "What does the speaker say about unknown words?", ["Guess from context first, use a dictionary for repeated words",
                                                            "Look up every unknown word", "Ignore all unknown words",
                                                            "Write each word down ten times"], listen=ADVICE),
    q(0, "According to the speaker, what is often the biggest problem in a real exam?", ["Time", "Grammar",
                                                                                         "Vocabulary", "Listening"], listen=ADVICE),
    q(0, "Which carriage was the man in?", ["Carriage nine", "Carriage seven", "Carriage three", "Carriage one"], listen=LOST),
    q(0, "What does the backpack look like?", ["Dark blue with a red stripe", "Red with a blue stripe",
                                               "Black with a laptop pocket", "Dark green"], listen=LOST),
    q(0, "Where can the man collect his backpack?", ["At window three", "At window nine",
                                                     "In carriage nine", "In Karaganda"], listen=LOST),
    q(0, "What must the man bring?", ["His passport", "His train ticket", "His laptop", "Nothing"], listen=LOST),
]

# ---------------- дописано к летнему КТ 2027: вторая часть ----------------

AI_TEXT = (
    "Artificial intelligence tools that can write texts and answer questions have quickly become part of student "
    "life. Supporters say they work like a personal tutor that is available at any time: a student can ask the "
    "same question five times without feeling embarrassed.\n\n"
    "Teachers, however, point out a problem. When students copy ready-made answers, they skip the most important "
    "part of learning — the effort of thinking. Studies of memory show that information we struggle to recall is "
    "remembered better than information we simply read.\n\n"
    "Some universities have responded by banning such tools. Others have taken a different approach and teach "
    "students how to use them responsibly: for example, to check their own solutions, to get hints instead of "
    "full answers, or to practise speaking a foreign language.\n\n"
    "Most educators now agree that the tools themselves are neither good nor bad. What matters is whether the "
    "student remains the one who does the thinking."
)

BIKES = (
    "Three years ago, the city introduced a bike-sharing system with two hundred bicycles and twenty stations. "
    "Users pay through a mobile app and can leave a bike at any station. The first thirty minutes of each ride are "
    "free for people with a monthly pass.\n\n"
    "The system turned out to be more popular than expected. In the first summer, the bikes were used more than "
    "one hundred thousand times, mostly for short trips between home, metro stations and universities. The city "
    "has since doubled the number of bicycles.\n\n"
    "Not everything went smoothly. In the first months, some bikes were damaged or left far from the stations. "
    "The operator solved the problem by adding GPS trackers and charging a fine to users who leave bikes outside "
    "the official zones. Cyclists also complain that there are still too few safe bike lanes on the main roads.\n\n"
    "The system closes from November to March because of snow and ice."
)

LETTER = (
    "Dear Ms Akhmetova,\n\n"
    "I am writing to apply for the position of junior data analyst advertised on your company's website. I "
    "graduated from university this summer with a degree in information systems, and I am currently doing an "
    "internship at a logistics company, where I prepare weekly reports using SQL and Python.\n\n"
    "I am particularly interested in your company because of its work with public transport data. During my "
    "studies I wrote my final project on passenger flows in the city metro, and I would be glad to continue in "
    "this field.\n\n"
    "My internship ends on 30 September, so I could start work from 1 October. I have attached my CV and a link to "
    "my project. I would be happy to provide any further information.\n\n"
    "Yours sincerely,\nNurlan Seitkali"
)

reading_q += [
    q(0, "What is the text mainly about?",
      ["How AI tools affect learning and how universities respond", "How to build an AI tool",
       "Why students feel embarrassed", "The history of artificial intelligence"], AI_TEXT),
    q(0, "Why do supporters compare AI tools to a personal tutor?",
      ["They are available at any time and students are not embarrassed to ask", "They are cheaper than teachers",
       "They give students higher marks", "They replace exams"], AI_TEXT),
    q(0, "What problem do teachers point out?",
      ["Copying answers means students skip the effort of thinking", "AI tools are too slow",
       "Students ask too many questions", "AI tools cannot answer questions"], AI_TEXT),
    q(0, "According to memory studies, information is remembered better when…",
      ["we have to make an effort to recall it", "we read it many times quickly",
       "an AI tool explains it", "we copy it"], AI_TEXT),
    q(0, "Which is an example of responsible use mentioned in the text?",
      ["Getting hints instead of full answers", "Writing the whole essay with AI",
       "Using AI during exams", "Copying solutions from friends"], AI_TEXT),
    q(0, "What is the conclusion of the text?",
      ["The student should remain the one who thinks", "AI tools should be banned everywhere",
       "AI tools are always harmful", "Teachers are no longer needed"], AI_TEXT),
    q(0, "Who can ride for the first thirty minutes for free?",
      ["People with a monthly pass", "Everyone", "University students only", "Tourists"], BIKES),
    q(0, "How many bicycles are there in the system now?",
      ["About four hundred", "Two hundred", "Twenty", "One hundred thousand"], BIKES),
    q(0, "What were the bikes mostly used for in the first summer?",
      ["Short trips between home, metro and universities", "Long trips outside the city",
       "Sports competitions", "Delivering goods"], BIKES),
    q(0, "How did the operator solve the problem of damaged and lost bikes?",
      ["By adding GPS trackers and fines", "By closing half of the stations",
       "By making all rides free", "By building new bike lanes"], BIKES),
    q(0, "What do cyclists complain about?",
      ["Too few safe bike lanes on main roads", "The price of the monthly pass",
       "The number of stations", "The mobile app"], BIKES),
    q(0, "Which statement is TRUE according to the text?",
      ["The system does not work in winter", "The system was less popular than expected",
       "Bikes must be returned to the same station", "The system opened ten years ago"], BIKES),
    q(0, "What is the purpose of the letter?",
      ["To apply for a job", "To complain about a service", "To invite someone to an event", "To ask for a refund"], LETTER),
    q(0, "What does Nurlan do at the moment?",
      ["He is an intern at a logistics company", "He is a university student",
       "He works with Ms Akhmetova", "He is a metro driver"], LETTER),
    q(0, "Why is Nurlan interested in this company?",
      ["Because it works with public transport data", "Because it is near his home",
       "Because it pays well", "Because his friend works there"], LETTER),
    q(0, "What was Nurlan's final project about?",
      ["Passenger flows in the city metro", "Logistics reports", "Learning Python", "Public transport prices"], LETTER),
    q(0, "When can Nurlan start working?",
      ["From 1 October", "From 30 September", "Immediately", "Next summer"], LETTER),
    q(0, "What has Nurlan sent together with the letter?",
      ["His CV and a link to his project", "His diploma", "A reference letter", "Nothing"], LETTER),
]

GYM = (
    "Trainer: Hi, are you here for the first time? "
    "Bota: Yes. I'd like to get fit, but I don't have much time — maybe three times a week. "
    "Trainer: That's enough to start. I'd suggest forty-five minutes per session: ten minutes of warm-up, "
    "thirty minutes of exercises and five minutes of stretching. "
    "Bota: Do I need to buy any equipment? "
    "Trainer: Just comfortable shoes and a water bottle. Everything else is here. "
    "Bota: And when is the gym least busy? "
    "Trainer: Early in the morning, before eight, or after nine in the evening."
)

PODCAST = (
    "Welcome back to our podcast about technology. Today's guest started her career as a school maths teacher. "
    "Five years ago she took an online programming course just out of curiosity, and now she works as a backend "
    "developer at a bank. She says the most difficult part was not learning the language, but learning to read "
    "other people's code. Her advice to beginners is to build small projects from the very first month instead of "
    "only watching video lessons."
)

ANNOUNCE = (
    "Dear students, please note the following changes. The English exam that was planned for Monday, the fifth of "
    "June, has been moved to Tuesday, the sixth, because of the public holiday. The exam will start at nine thirty "
    "instead of nine. It will take place in room 214, not in the main hall. Remember to bring your student card and "
    "two pens. Phones must be switched off and left in your bags."
)

FLAT = (
    "Agent: Hello, you called about the flat on Abay Street? "
    "Yerlan: Yes. Is it still available? "
    "Agent: It is. It's a one-bedroom flat on the fifth floor, two hundred thousand tenge a month. "
    "Yerlan: Are bills included? "
    "Agent: Internet is included, but electricity and water are paid separately. "
    "Yerlan: Is there a lift? "
    "Agent: Unfortunately not, the building is quite old. But it's only five minutes' walk from the metro. "
    "Yerlan: Can I see it tomorrow after work, around seven? "
    "Agent: Seven is fine."
)

listening_q += [
    q(0, "How often does Bota plan to go to the gym?", ["Three times a week", "Every day", "Once a week", "Twice a week"], listen=GYM),
    q(0, "How long should each session last?", ["Forty-five minutes", "Thirty minutes", "Ten minutes", "An hour"], listen=GYM),
    q(0, "What does Bota need to bring?", ["Comfortable shoes and a water bottle", "Her own weights",
                                           "A yoga mat", "Nothing at all"], listen=GYM),
    q(0, "When is the gym least busy?", ["Before eight in the morning or after nine in the evening",
                                         "At lunchtime", "Between six and eight in the evening", "On Saturday afternoons"], listen=GYM),
    q(0, "What was the guest's first job?", ["A school maths teacher", "A bank manager",
                                            "A backend developer", "A podcast host"], listen=PODCAST),
    q(0, "Why did she take the programming course?", ["Out of curiosity", "Because her school closed",
                                                      "Because the bank asked her", "To become a teacher"], listen=PODCAST),
    q(0, "What was the most difficult part for her?", ["Reading other people's code", "Learning the language",
                                                       "Finding a job", "Watching video lessons"], listen=PODCAST),
    q(0, "What does she advise beginners to do?", ["Build small projects from the first month",
                                                   "Watch as many video lessons as possible",
                                                   "Start by reading other people's code", "Become a teacher first"], listen=PODCAST),
    q(0, "Why has the exam been moved?", ["Because of a public holiday", "Because the teacher is ill",
                                          "Because the main hall is closed", "Because students asked"], listen=ANNOUNCE),
    q(0, "When will the exam take place now?", ["On Tuesday, 6 June, at 9:30", "On Monday, 5 June, at 9:00",
                                                "On Tuesday, 6 June, at 9:00", "On Monday, 5 June, at 9:30"], listen=ANNOUNCE),
    q(0, "Where will the exam take place?", ["In room 214", "In the main hall", "In room 240", "Online"], listen=ANNOUNCE),
    q(0, "What should students do with their phones?", ["Switch them off and leave them in their bags",
                                                        "Give them to the teacher", "Leave them at home",
                                                        "Use them as a calculator"], listen=ANNOUNCE),
    q(0, "How much is the rent?", ["200,000 tenge a month", "150,000 tenge a month",
                                   "250,000 tenge a month", "500,000 tenge a month"], listen=FLAT),
    q(0, "What is included in the rent?", ["Internet", "Electricity", "Water", "All bills"], listen=FLAT),
    q(0, "What is a disadvantage of the flat?", ["There is no lift", "It is far from the metro",
                                                 "It has no internet", "It is on the first floor"], listen=FLAT),
    q(0, "When will Yerlan see the flat?", ["Tomorrow at about seven", "Today after work",
                                            "Tomorrow morning", "In five days"], listen=FLAT),
]

grammar_q += [
    c(0, "My father is ___ engineer, and my mother is ___ doctor.", ["an … a", "a … an", "the … the", "— … —"]),
    c(0, "I go to ___ bed at eleven.", ["—", "the", "a", "an"]),
    c(0, "Can you play ___ guitar?", ["the", "a", "an", "—"]),
    c(0, "___ Caspian Sea is the largest lake on Earth.", ["The", "A", "An", "—"]),
    c(1, "I've lived here ___ 2018.", ["since", "for", "from", "during"]),
    c(1, "We stayed in Burabay ___ a week.", ["for", "since", "during", "ago"]),
    c(1, "He fell asleep ___ the film.", ["during", "for", "since", "while"]),
    c(1, "The cat jumped ___ the window and ran away.", ["out of", "off", "off of", "outside of"]),
    c(2, "You ___ pay for the museum on Sundays — it's free.", ["don't have to", "mustn't", "can't", "shouldn't to"]),
    c(2, "I ___ go now, or I'll miss my bus.", ["must", "can", "may", "would"]),
    c(2, "She ___ have forgotten about the meeting — she never misses one.", ["can't", "must", "should", "has to"]),
    c(3, "If I had known about the party, I ___.", ["would have come", "would come", "will come", "came"]),
    c(3, "If you ___ the button, the machine starts.", ["press", "pressed", "will press", "would press"]),
    c(3, "What would you do if you ___ a million dollars?", ["won", "win", "will win", "had won"]),
    c(4, "The windows ___ every spring.", ["are washed", "wash", "are washing", "washed"]),
    c(4, "The thief ___ by the police last night.", ["was caught", "caught", "is caught", "has caught"]),
    c(4, "This museum ___ by thousands of tourists every year.", ["is visited", "visits", "is visiting", "visited"]),
    c(5, "The film was so ___ that I fell asleep. (BORE)", ["boring", "bored", "boredom", "bore"]),
    c(5, "We need to find a ___ to this problem. (SOLVE)", ["solution", "solvent", "solving", "solved"]),
    c(5, "It's ___ to drive without a licence. (LEGAL)", ["illegal", "unlegal", "dislegal", "inlegal"]),
]

vocab_q += [
    c(0, "Can you ___ the shopping on your way home?", ["do", "make", "take", "have"]),
    c(0, "We ___ a great time at the party.", ["had", "made", "did", "took"]),
    c(0, "The company ___ a profit last year.", ["made", "did", "took", "had"]),
    c(0, "Don't ___ a risk — check the data twice.", ["take", "make", "do", "have"]),
    c(1, "I'm tired ___ waiting.", ["of", "from", "with", "about"]),
    c(1, "She is responsible ___ the budget.", ["for", "of", "to", "about"]),
    c(1, "He is married ___ a doctor.", ["to", "with", "on", "by"]),
    c(1, "I agree ___ you completely.", ["with", "to", "on", "for"]),
    c(1, "What's the difference ___ these two answers?", ["between", "among", "of", "in"]),
    c(2, "The ___ of living in big cities is rising.", ["cost", "price", "value", "money"]),
    c(2, "I can't ___ this bag — it's too expensive.", ["afford", "allow", "permit", "spend"]),
    c(2, "The ___ from my flat to the university is three kilometres.", ["distance", "way", "length", "road"]),
    c(2, "He ___ the exam and had to take it again.", ["failed", "lost", "missed", "dropped"]),
    c(2, "I ___ the bus and had to walk.", ["missed", "lost", "failed", "passed"]),
    c(2, "He ___ hello and sat down next to me.", ["said", "told", "spoke", "talked"]),
    c(2, "Please ___ attention to the last question.", ["pay", "give", "make", "take"]),
    c(3, "Choose the synonym of «enormous».", ["huge", "tiny", "average", "narrow"]),
    c(3, "Choose the antonym of «increase».", ["decrease", "grow", "raise", "expand"]),
    c(3, "Choose the synonym of «brief».", ["short", "long", "detailed", "slow"]),
    c(3, "The meeting was ___ because the director was ill.", ["called off", "called up", "called back", "called in"]),
    c(3, "I can't ___ with my neighbours' noise any longer.", ["put up", "put off", "put on", "put away"]),
    c(3, "She ___ a great idea for our project.", ["came up with", "came across", "came down", "came over"]),
    c(3, "Please ___ the form and return it to reception.", ["fill in", "fill up", "fill on", "fill at"]),
    c(3, "I ___ an old friend in the street yesterday.", ["ran into", "ran out", "ran over", "ran after"]),
]

grammar2_q += [
    c(0, "This laptop is ___ expensive than mine.", ["more", "most", "much", "the more"]),
    c(0, "Of all the students, Asel works ___.", ["the hardest", "harder", "the most hard", "hardest of"]),
    c(1, "I can't afford ___ a new car.", ["to buy", "buying", "buy", "bought"]),
    c(1, "Do you feel like ___ out tonight?", ["going", "to go", "go", "went"]),
    c(1, "He managed ___ the problem on his own.", ["to solve", "solving", "solve", "solved"]),
    c(2, "«I'm working on a new project», he said. → He said he ___ on a new project.", ["was working", "is working", "has worked", "works"]),
    c(2, "«Where did you buy it?» she asked. → She asked where I ___ it.", ["had bought", "did buy", "bought it", "have bought"]),
    c(3, "The people ___ we met on holiday were very friendly.", ["who", "which", "whose", "what"]),
    c(3, "Do you know the reason ___ she left?", ["why", "which", "who", "what"]),
    c(4, "Only ___ students passed the difficult exam.", ["a few", "a little", "much", "little"]),
    c(4, "Could I have ___ water, please?", ["some", "many", "few", "a few"]),
    c(5, "It's the first time I ___ sushi.", ["have tried", "try", "tried", "am trying"]),
    c(5, "She ___ dinner when the guests arrived, so they helped her.", ["was still cooking", "still cooks", "has still cooked", "still cook"]),
    c(5, "We ___ for the bus for twenty minutes when it finally came.", ["had been waiting", "have been waiting", "waited", "are waiting"]),
    c(5, "I promise I ___ you back tomorrow.", ["will pay", "pay", "have paid", "paid"]),
    c(5, "Hurry up! The lesson ___ in five minutes.", ["starts", "started", "has started", "had started"]),
    c(5, "He ___ to the gym twice this week.", ["has been", "was", "goes", "had been"]),
    c(5, "I ___ a strange noise while I was reading.", ["heard", "was hearing", "have heard", "hear"]),
    c(5, "Kazakhstan ___ independence in 1991.", ["gained", "has gained", "gains", "was gaining"]),
    c(5, "They ___ married for twenty years next month.", ["will have been", "are", "have been", "were"]),
]

# ---------------- english-6: времена — система и практика ----------------

tenses_sections = [
    section(
        "Настоящее: Simple, Continuous, Perfect, Perfect Continuous", "lesson",
        T(["Время", "Формула", "Когда", "Пример"],
          ["Present Simple", "V / V+s", "привычки, факты, расписания", "She works in a bank."],
          ["Present Continuous", "am/is/are + V-ing", "сейчас, временно, планы на будущее", "I'm reading a great book."],
          ["Present Perfect", "have/has + V3", "результат к настоящему, опыт, «уже/ещё не»", "I have lost my keys."],
          ["Present Perfect Continuous", "have/has been + V-ing", "длится до сих пор (for/since), процесс", "She has been studying for three hours."]),
        L("Глаголы состояния (know, like, want, believe, own, need) обычно **не** ставятся в Continuous: `I know`, не `I am knowing`.",
          "Present Perfect не сочетается с точным прошлым временем: `I saw him yesterday`, не `I have seen him yesterday`."),
    ),
    section(
        "Прошедшее: Simple, Continuous, Perfect, Perfect Continuous", "lesson",
        T(["Время", "Формула", "Когда", "Пример"],
          ["Past Simple", "V2 / V+ed", "завершённое действие в прошлом, цепочка событий", "He came home and had dinner."],
          ["Past Continuous", "was/were + V-ing", "процесс в момент в прошлом, фон", "I was sleeping when you called."],
          ["Past Perfect", "had + V3", "раньше другого прошлого действия", "The film had started when we arrived."],
          ["Past Perfect Continuous", "had been + V-ing", "длилось до момента в прошлом", "They had been waiting for an hour."]),
        P("`used to + V` — прошлая привычка, которой больше нет: `I used to live in Taraz`."),
    ),
    section(
        "Будущее: will, be going to, Continuous, Perfect", "lesson",
        T(["Форма", "Когда", "Пример"],
          ["will + V", "решение в момент речи, обещание, прогноз-мнение", "I'll help you. I think it will rain."],
          ["be going to + V", "намерение, прогноз по признакам", "Look at the clouds — it's going to rain."],
          ["Present Continuous", "договорённость", "I'm meeting Asel at six."],
          ["Present Simple", "расписание", "The train leaves at 7:40."],
          ["Future Continuous", "процесс в момент в будущем", "This time tomorrow I'll be flying to Seoul."],
          ["Future Perfect", "завершится к моменту в будущем", "By June I will have finished the course."]),
        P("После **when, if, as soon as, before, after, until** о будущем — Present Simple: `I'll call you when I arrive`."),
    ),
    section(
        "Маркеры времени", "lesson",
        T(["Маркер", "Время"],
          ["always, usually, often, every day", "Present Simple"],
          ["now, at the moment, Look!, Listen!", "Present Continuous"],
          ["already, yet, just, ever, never, so far, recently", "Present Perfect"],
          ["for, since, how long, all day", "Perfect Continuous"],
          ["yesterday, ago, last week, in 2019", "Past Simple"],
          ["by the time, before (в прошлом)", "Past Perfect"],
          ["tomorrow, next year, soon", "Future"],
          ["by + момент в будущем", "Future Perfect"]),
    ),
    section(
        "Согласование времён", "lesson",
        P("Если главный глагол в прошедшем (said, thought, knew), время в придаточном «сдвигается» на шаг назад."),
        T(["Было", "Стало"],
          ["Present Simple", "Past Simple"],
          ["Present Continuous", "Past Continuous"],
          ["Present Perfect / Past Simple", "Past Perfect"],
          ["will", "would"],
          ["can / may", "could / might"]),
        Q("He thought that she was at home. I knew he would help."),
    ),
    section(
        "Шпаргалка", "cheatsheet",
        L("Simple — факт/привычка; Continuous — процесс; Perfect — результат к моменту; Perfect Continuous — длительность до момента.",
          "yesterday / ago / in 2019 → Past Simple, не Present Perfect.",
          "for + период, since + начало.",
          "when / if / until + Present Simple о будущем.",
          "said → сдвиг времени назад: is → was, will → would."),
    ),
]

tenses_q = [
    c(0, "My father ___ in a hospital. He's a surgeon.", ["works", "is working", "has worked", "work"]),
    c(0, "Don't disturb Aliya — she ___ for her exam.", ["is studying", "studies", "has studied", "study"]),
    c(0, "I ___ this film three times already.", ["have seen", "saw", "am seeing", "see"]),
    c(0, "They ___ the house since nine o'clock and they're still not finished.", ["have been cleaning", "clean", "cleaned", "are cleaned"]),
    c(0, "This bag ___ to my sister.", ["belongs", "is belonging", "has been belonging", "belonging"]),
    c(0, "This week I ___ at my aunt's flat because mine is being repaired.", ["am staying", "stay", "have stayed", "stays"]),
    c(0, "___ you ever ___ horse meat?", ["Have … tried", "Did … try", "Are … trying", "Do … tried"]),
    c(0, "Your eyes are red. ___ you ___?", ["Have … been crying", "Did … cry", "Do … cry", "Are … cried"]),
    c(0, "The shop ___ at 9 a.m. every day.", ["opens", "is opening", "has opened", "open"]),
    c(0, "He ___ his homework yet.", ["hasn't finished", "didn't finish", "doesn't finish", "isn't finishing"]),
    c(1, "Columbus ___ America in 1492.", ["reached", "has reached", "had been reaching", "was reaching"]),
    c(1, "I ___ along the street when I saw an old friend.", ["was walking", "walked", "had walked", "have walked"]),
    c(1, "When we got to the stadium, the match ___.", ["had already begun", "already began", "has already begun", "was already beginning"]),
    c(1, "She was tired because she ___ all day.", ["had been working", "has been working", "worked", "is working"]),
    c(1, "While Dana ___ the dishes, her brother was doing his homework.", ["was washing", "washed", "had washed", "has washed"]),
    c(1, "I ___ smoke, but I gave up five years ago.", ["used to", "use to", "was used to", "am used to"]),
    c(1, "He opened the door, ___ the light and sat down.", ["turned on", "was turning on", "had turned on", "has turned on"]),
    c(1, "We ___ each other before the conference, so we didn't need introductions.", ["had met", "met", "have met", "were meeting"]),
    c(1, "What ___ you ___ when the earthquake started?", ["were … doing", "did … do", "had … done", "have … done"]),
    c(1, "By the time the ambulance arrived, the man ___ consciousness.", ["had lost", "lost", "has lost", "was losing"]),
    c(2, "— The phone is ringing. — Don't worry, I ___ it.", ["'ll answer", "'m going to answer", "answer", "'m answering"]),
    c(2, "We have bought the tickets. We ___ to Turkey in July.", ["are going to fly", "will fly", "fly", "would fly"]),
    c(2, "I'll phone you as soon as I ___ home.", ["get", "will get", "am getting", "got"]),
    c(2, "This time tomorrow we ___ our final exam.", ["will be taking", "will take", "take", "are taken"]),
    c(2, "By 2030 the company ___ ten new offices.", ["will have opened", "will open", "opens", "is opening"]),
    c(2, "The conference ___ at 10 a.m. on Monday — it's in the programme.", ["starts", "will have started", "is going to starting", "has started"]),
    c(2, "Careful! You ___ that glass!", ["are going to drop", "will have dropped", "drop", "dropped"]),
    c(2, "I promise I ___ anyone your secret.", ["won't tell", "am not telling", "don't tell", "haven't told"]),
    c(2, "Don't leave until I ___ back.", ["come", "will come", "am coming", "came"]),
    c(3, "She has worked here ___ 2021.", ["since", "for", "ago", "during"]),
    c(3, "I met him two years ___.", ["ago", "since", "for", "before now"]),
    c(3, "Have you finished your report ___?", ["yet", "already", "since", "ago"]),
    c(3, "He has ___ come back from Almaty — he's still unpacking.", ["just", "yet", "ago", "since"]),
    c(3, "We have been living here ___ ten years.", ["for", "since", "ago", "from"]),
    q(3, "Which time expression requires the Past Simple?", ["last summer", "so far", "already", "since Monday"]),
    q(3, "Choose the correct sentence.", ["I visited Rome last year.", "I have visited Rome last year.", "I was visited Rome last year.", "I have been visit Rome last year."]),
    c(4, "She said that she ___ tired.", ["was", "is being", "will be", "has"]),
    c(4, "I thought you ___ at work today.", ["were", "are", "will be", "have been"]),
    c(4, "He told me he ___ the email the day before.", ["had sent", "has sent", "sends", "will send"]),
    c(4, "They promised that they ___ on time.", ["would arrive", "will arrive", "arrive", "have arrived"]),
    c(4, "I knew that she ___ speak Chinese.", ["could", "can", "will can", "is able"]),
    c(4, "She asked me how long I ___ English.", ["had been learning", "has been learning", "am learning", "learn"]),
]

# ---------------- english-7: чтение 2 — длинные тексты ----------------

reading2_sections = [
    section(
        "Главная мысль и заголовок", "lesson",
        L("Главная мысль обычно стоит в первом или последнем абзаце; середина её раскрывает.",
          "Верный заголовок охватывает **весь** текст. Слишком узкий вариант описывает один абзац, слишком широкий — тему вообще.",
          "Проверка: подходит ли вариант к каждому абзацу? Если хотя бы к одному нет — это не главная мысль."),
    ),
    section(
        "Детали и перефразирование", "lesson",
        L("Ответ на вопрос о детали почти всегда **перефразирован**: в тексте `doubled`, в варианте `increased twofold`.",
          "Ищите в тексте ключевое слово вопроса: имя, число, дату, название — и читайте 2–3 предложения рядом.",
          "Вариант, который повторяет слова текста дословно, часто ловушка: проверьте, не изменён ли смысл."),
    ),
    section(
        "Вывод (inference)", "lesson",
        P("Вопросы `What can be inferred…`, `The author suggests…`, `It is implied that…` — ответа нет прямым текстом, "
          "но он **обязательно следует** из сказанного."),
        L("Отбрасывайте варианты, для которых нужны знания «из жизни», а не из текста.",
          "Отбрасывайте слишком сильные утверждения: all, always, never, the only."),
    ),
    section(
        "Слово в контексте и отношение автора", "lesson",
        L("Значение слова: подставьте каждый вариант вместо слова — смысл предложения не должен поменяться.",
          "Отношение автора: ищите оценочные слова — fortunately, surprisingly, unfortunately, worrying, promising.",
          "Цель абзаца: to give an example, to compare, to explain a cause, to describe a problem, to propose a solution."),
    ),
    section(
        "True / False / Not given", "lesson",
        T(["Ответ", "Когда"],
          ["True", "текст говорит то же самое (другими словами)"],
          ["False", "текст говорит противоположное"],
          ["Not given", "в тексте об этом нет информации — даже если в жизни это правда"]),
    ),
    section(
        "Шпаргалка", "cheatsheet",
        L("Сначала вопросы, потом текст.", "Главная мысль — подходит ко всем абзацам.", "Деталь — ключевое слово → соседние предложения.",
          "Inference — следует из текста, без внешних знаний.", "Not given ≠ False."),
    ),
]

MUSEUMS = (
    "Not long ago, a museum visit meant walking quietly past glass cases and reading small labels. Today, many "
    "museums are trying hard to change that image. They offer touch screens, audio guides in several languages and "
    "even virtual reality headsets that let visitors walk through ancient cities.\n\n"
    "The main reason for these changes is competition. Museums now compete for people's free time with cinemas, "
    "shopping centres and, above all, the internet. Young people in particular expect to interact with what they "
    "see rather than simply look at it.\n\n"
    "Not everyone is happy about this trend. Some historians argue that screens distract visitors from the real "
    "objects, which are the whole point of a museum. They point out that people often spend more time playing with "
    "a tablet than looking at a two-thousand-year-old vase standing next to it.\n\n"
    "The most successful museums seem to have found a balance. They use technology to tell the story behind an "
    "object, but they make sure that the object itself remains at the centre of the visit."
)

PLASTIC = (
    "Every year, millions of tonnes of plastic end up in the world's oceans. Much of it breaks down into tiny pieces "
    "called microplastics, which are smaller than five millimetres. These pieces have been found almost everywhere: "
    "in Arctic ice, in deep-sea fish and even in drinking water.\n\n"
    "Scientists are still studying how microplastics affect human health. Some laboratory studies suggest that they "
    "may cause inflammation, but researchers stress that more evidence is needed before firm conclusions can be "
    "drawn.\n\n"
    "What is already clear is that the problem is easier to prevent than to solve. Once microplastics are in the "
    "ocean, it is almost impossible to remove them. For this reason, many countries have banned single-use plastic "
    "bags and straws, and some companies are developing packaging made from seaweed or mushrooms.\n\n"
    "Individuals can help too. Carrying a reusable bottle, choosing products with less packaging and recycling "
    "correctly may seem like small steps, but multiplied by millions of people, they make a real difference."
)

HABITS = (
    "Why do so many New Year's resolutions fail by February? According to psychologists, the problem is not a lack "
    "of willpower but the way we set our goals. «I will exercise more» sounds good, but it is too vague to guide "
    "behaviour on a busy Tuesday evening.\n\n"
    "Researchers recommend linking a new habit to an existing one. For example, «After I make my morning coffee, I "
    "will do ten push-ups.» The old habit works as a reminder, so the new action does not depend on memory or mood.\n\n"
    "Another useful idea is to make the first step ridiculously small. Someone who wants to read more might start "
    "with just two pages a day. It sounds too easy to matter, but small actions repeated daily build the identity of "
    "«a person who reads», and the amount naturally grows.\n\n"
    "Finally, experts warn against the «all-or-nothing» mindset. Missing one day is normal; the danger is missing "
    "two days in a row, because that is how a habit quietly disappears."
)

STEPPE = (
    "For centuries, the nomads of the Kazakh steppe moved with their herds between summer and winter pastures. Their "
    "way of life was shaped by the climate: hot, dry summers and long, freezing winters with strong winds.\n\n"
    "The yurt was perfectly suited to this life. A family could take it apart in about an hour and load it onto two "
    "or three camels. Its round shape helped it stand up to the wind, and the felt walls kept the heat inside in "
    "winter while letting air flow in summer. The opening at the top, the shanyrak, let out smoke from the fire and "
    "let in daylight.\n\n"
    "The shanyrak had a meaning beyond its practical use. It was passed down from father to youngest son and "
    "symbolised the continuity of the family. Even today it appears on the national emblem of Kazakhstan.\n\n"
    "Although few people live as nomads now, yurts are still put up for holidays such as Nauryz and used as summer "
    "cafés and guest houses."
)

VOLUNTEER = (
    "When Madina finished university, she did not go straight into a job. Instead, she spent six months as a "
    "volunteer teacher in a village school in the east of the country. «My friends thought I was wasting time,» she "
    "says. «In fact, it was the most useful half-year of my life.»\n\n"
    "The school had only one computer and no English teacher. Madina organised evening classes for children and, "
    "later, for their parents. She admits that the first weeks were hard: she had never planned a lesson before, "
    "and the internet connection worked only in the morning.\n\n"
    "What she gained, she says, was confidence. «When you stand in front of thirty children with no textbook, you "
    "learn to think fast.» Employers noticed this too. At her first job interview, the manager spent most of the "
    "time asking about the village, not about her diploma.\n\n"
    "Madina now works in a training company and encourages graduates to consider volunteering before starting their "
    "careers."
)

COFFEE = (
    "Coffee is one of the most widely traded agricultural products in the world, but its future is uncertain. Most "
    "of the coffee we drink comes from a single species, arabica, which grows well only within a narrow range of "
    "temperatures.\n\n"
    "As the climate warms, the areas suitable for arabica are shrinking. One study estimates that by 2050 the land "
    "where it can be grown may fall by half. Farmers in some regions have already moved their plantations higher up "
    "the mountains, where it is cooler, but this option is limited.\n\n"
    "Scientists are looking for solutions in nature. There are more than one hundred wild coffee species, and some of "
    "them tolerate heat much better than arabica. Until recently, these species were ignored because their taste was "
    "considered poor. However, tasting panels have found that at least one of them, grown in Sierra Leone, has a "
    "flavour surprisingly close to arabica.\n\n"
    "Saving the wild species is now urgent: many of them are themselves threatened by deforestation."
)

SPACE = (
    "Space exploration was once possible only for the richest governments. Today, private companies launch rockets, "
    "deliver cargo to the International Space Station and plan to send tourists on short trips beyond the "
    "atmosphere.\n\n"
    "The biggest change has been the cost. Reusable rockets, which land back on Earth after delivering their load, "
    "have made launches several times cheaper. As a result, universities and even school projects can now afford "
    "to send small satellites into orbit.\n\n"
    "However, the growing number of satellites creates a new problem: space debris. Thousands of old satellites and "
    "rocket parts are circling the Earth at high speed. A collision with even a small piece can destroy a working "
    "satellite and create more debris.\n\n"
    "Experts believe international rules are needed, for example requiring companies to bring their satellites down "
    "at the end of their working life. Without such rules, some useful orbits could become too dangerous to use."
)

LANG = (
    "Is it true that children learn languages more easily than adults? The answer is «yes and no». Children who move "
    "to a new country usually develop a more natural accent than their parents. They also seem to pick up grammar "
    "without thinking about rules.\n\n"
    "Adults, however, have advantages of their own. In the first months of learning, they often progress faster "
    "than children because they can use their knowledge of their first language, study systematically and "
    "understand explanations.\n\n"
    "Researchers now think that the biggest difference is not age itself but the conditions of learning. A child at "
    "school hears the new language for many hours every day, plays with other children and is not afraid of making "
    "mistakes. An adult often studies two hours a week and worries about sounding silly.\n\n"
    "The practical conclusion is encouraging: adults who increase their contact with the language and accept "
    "mistakes as part of the process can achieve a very high level."
)

reading2_q = [
    q(0, "What is the best title for the text?", ["Museums in the Digital Age", "How to Make a Virtual Reality Headset",
                                                  "Why Young People Hate Museums", "The History of Ancient Vases"], MUSEUMS),
    q(1, "According to the text, what do museums mainly compete with?", ["Other ways of spending free time, especially the internet",
                                                                          "Other museums", "Universities", "Historians"], MUSEUMS),
    q(1, "What do some historians criticise?", ["Screens distracting visitors from real objects", "The high price of tickets",
                                                 "The lack of audio guides", "Visitors touching ancient objects"], MUSEUMS),
    q(2, "What can be inferred about the most successful museums?", ["They use technology to support the objects, not replace them",
                                                                      "They have removed all glass cases", "They no longer show real objects",
                                                                      "They are only visited by young people"], MUSEUMS),
    q(4, "True, False or Not given? «Young people expect to interact with exhibits.»", ["True", "False", "Not given"], MUSEUMS),
    q(0, "What is the main idea of the text?", ["Microplastics are a widespread problem that is better prevented than solved",
                                                 "Microplastics are definitely dangerous to health", "Plastic bags are made of seaweed",
                                                 "Arctic ice is melting because of plastic"], PLASTIC),
    q(1, "How large are microplastics?", ["Smaller than five millimetres", "About five centimetres", "Larger than a plastic bag", "The text does not say"], PLASTIC),
    q(3, "What is the author's attitude to research on microplastics and health?", ["Careful: more evidence is needed",
                                                                                     "Certain that they cause illness", "Not interested", "Angry with scientists"], PLASTIC),
    q(1, "Why have many countries banned single-use bags and straws?", ["Because removing microplastics from the ocean is almost impossible",
                                                                         "Because they are expensive", "Because seaweed is cheaper", "Because fish eat straws"], PLASTIC),
    q(4, "True, False or Not given? «Microplastics have been found in drinking water.»", ["True", "False", "Not given"], PLASTIC),
    q(4, "True, False or Not given? «Seaweed packaging is cheaper than plastic packaging.»", ["Not given", "True", "False"], PLASTIC),
    q(0, "What is the text mainly about?", ["Practical ways to build new habits", "Why willpower is the key to success",
                                             "The history of New Year's resolutions", "How to drink coffee in the morning"], HABITS),
    q(1, "Why do many resolutions fail, according to psychologists?", ["The goals are too vague", "People lack willpower",
                                                                        "February is a difficult month", "People exercise too much"], HABITS),
    q(1, "What is the purpose of linking a new habit to an old one?", ["The old habit works as a reminder", "It makes the habit harder",
                                                                        "It saves money", "It improves mood"], HABITS),
    q(3, "In the text, «ridiculously small» means…", ["so small that it seems almost silly", "very difficult", "dangerous", "expensive"], HABITS),
    q(2, "What can be inferred from the last paragraph?", ["Occasional mistakes are acceptable if you return quickly",
                                                            "You must never miss a day", "Habits disappear after one missed day",
                                                            "Experts recommend an all-or-nothing approach"], HABITS),
    q(0, "What is the text mainly about?", ["The yurt and its role in nomadic life", "Modern cafés in Kazakhstan",
                                             "Climate change in the steppe", "How camels are used today"], STEPPE),
    q(1, "Why did the yurt suit the nomadic way of life?", ["It could be taken apart and moved quickly", "It was made of stone",
                                                             "It had many rooms", "It was always built near cities"], STEPPE),
    q(1, "What was the practical purpose of the shanyrak?", ["To let out smoke and let in daylight", "To keep out the wind",
                                                              "To store food", "To hold the felt walls together"], STEPPE),
    q(3, "The shanyrak «symbolised the continuity of the family». «Continuity» means…", ["continuing without a break over time",
                                                                                         "a sudden change", "wealth", "a quarrel"], STEPPE),
    q(4, "True, False or Not given? «Most Kazakhs still live as nomads today.»", ["False", "True", "Not given"], STEPPE),
    q(1, "What did Madina do after university?", ["She volunteered as a teacher in a village", "She started a job immediately",
                                                   "She studied abroad", "She opened a training company"], VOLUNTEER),
    q(1, "What problem did Madina face at first?", ["She had no experience of planning lessons", "The children did not want to learn",
                                                     "The school had no pupils", "Her friends visited her too often"], VOLUNTEER),
    q(2, "Why did the manager ask mostly about the village?", ["He found her volunteer experience more interesting than her diploma",
                                                                "He did not like her diploma", "He was from that village", "He wanted to send her back"], VOLUNTEER),
    q(3, "How did Madina's friends feel about her decision at first?", ["They thought it was a waste of time", "They were proud",
                                                                         "They wanted to join her", "They did not know about it"], VOLUNTEER),
    q(4, "True, False or Not given? «Madina taught both children and adults.»", ["True", "False", "Not given"], VOLUNTEER),
    q(0, "What is the main idea of the text?", ["Climate change threatens arabica, and wild species may offer a solution",
                                                 "Arabica is the most expensive coffee", "Coffee causes deforestation",
                                                 "Sierra Leone is the biggest coffee producer"], COFFEE),
    q(1, "Why is arabica sensitive to climate change?", ["It grows well only in a narrow range of temperatures", "It needs a lot of rain",
                                                          "It grows only in Africa", "It is a wild species"], COFFEE),
    q(1, "Why have some farmers moved their plantations higher up the mountains?", ["Because it is cooler there", "Because the soil is richer",
                                                                                     "Because of deforestation", "Because of tourists"], COFFEE),
    q(3, "In the third paragraph, the word «tolerate» is closest in meaning to…", ["cope with", "avoid", "produce", "need"], COFFEE),
    q(4, "True, False or Not given? «All wild coffee species taste as good as arabica.»", ["False", "True", "Not given"], COFFEE),
    q(1, "What has made space launches cheaper?", ["Reusable rockets", "Government money", "Space tourists", "Smaller astronauts"], SPACE),
    q(1, "Who can now afford to send small satellites into orbit?", ["Even universities and school projects", "Only rich governments",
                                                                      "Only private companies", "Nobody"], SPACE),
    q(3, "What is the purpose of the third paragraph?", ["To describe a new problem", "To give an example of success",
                                                          "To compare countries", "To describe the history of rockets"], SPACE),
    q(2, "What can be inferred about space debris?", ["The more satellites there are, the bigger the risk", "It is harmless",
                                                       "It has already been removed", "It only affects old satellites"], SPACE),
    q(1, "What rule do experts suggest?", ["Bringing satellites down at the end of their working life", "Banning private companies",
                                            "Stopping all launches", "Building bigger satellites"], SPACE),
    q(0, "What is the best title for the text?", ["Age and Language Learning: Myths and Conditions", "Why Children Are Better at Everything",
                                                  "How to Lose an Accent", "Grammar Rules for Adults"], LANG),
    q(1, "In what way do adults often do better than children?", ["They progress faster in the first months", "They develop a better accent",
                                                                   "They are less afraid of mistakes", "They play more"], LANG),
    q(1, "According to researchers, what is the biggest difference between children and adults?", ["The conditions of learning",
                                                                                                    "Age itself", "Intelligence", "Memory"], LANG),
    q(3, "What is the author's attitude in the last paragraph?", ["Optimistic", "Pessimistic", "Angry", "Indifferent"], LANG),
    q(4, "True, False or Not given? «Children learn grammar by memorising rules.»", ["False", "True", "Not given"], LANG),
]

# ---------------- english-8: аудирование 2 ----------------

listening2_sections = [
    section(
        "Числа, даты, время и цены", "lesson",
        T(["Звучит", "Пишем"],
          ["thirteen / thirty", "13 / 30 — ударение: thirTEEN, THIRty"],
          ["a quarter past six / twenty to eight", "6:15 / 7:40"],
          ["the twenty-first of March", "21 March"],
          ["two thousand and five", "2005"],
          ["nine ninety-nine", "9.99"],
          ["double three", "33 (в телефонах)"]),
        P("Часто звучат два числа: сначала неверное, потом поправка — `not 15, sorry, 50`. Верное — последнее."),
    ),
    section(
        "Мнение и намерение говорящего", "lesson",
        L("Мнение выдают слова: `I'd rather…`, `To be honest…`, `I'm not keen on…`, `It's worth it`, `I can't stand…`.",
          "Согласие и несогласие: `Exactly`, `Fair enough` vs. `I'm not so sure`, `I see your point, but…`.",
          "Намерение: `I'm thinking of…`, `I've decided to…`, `I might…` (неуверенно)."),
        Q("«I suppose it's fine» — вежливое, но слабое согласие; «It's absolutely perfect» — сильное."),
    ),
    section(
        "Объявления и инструкции", "lesson",
        L("В объявлениях важны: что изменилось, где, когда, что нужно сделать слушателю.",
          "Слова-сигналы: `please note`, `instead of`, `due to`, `make sure`, `don't forget`.",
          "В инструкциях порядок действий: `first`, `then`, `after that`, `finally`."),
    ),
]

BANK = (
    "Clerk: Good afternoon. How can I help you? "
    "Arman: I'd like to open a savings account. "
    "Clerk: Certainly. For a savings account we need your ID card and a phone number. The interest rate is twelve "
    "percent a year if you keep the money for at least six months. "
    "Arman: Six months? I thought it was three. "
    "Clerk: It used to be three, but the rules changed in January. "
    "Arman: I see. Can I add money online? "
    "Clerk: Yes, through our app, at any time. But withdrawals are only possible at a branch."
)

CINEMA = (
    "Asel: Shall we go to the cinema on Friday? There's a new science fiction film. "
    "Marat: Hmm, to be honest, I'm not keen on science fiction. Is there anything else? "
    "Asel: There's a comedy, but the reviews are terrible. "
    "Marat: Then what about the documentary about the Altai mountains? My brother saw it and said it was worth it. "
    "Asel: A documentary on a Friday night? Well… fine, I'll give it a try. The evening show starts at eight fifteen. "
    "Marat: Great. Let's meet at the entrance at eight."
)

TOUR = (
    "Good morning, everyone, and welcome to the city walking tour. The tour takes about two hours. We'll start here "
    "at the old railway station, then walk along the river to the central mosque, and finish at the Green Market, "
    "where you'll have forty minutes of free time. Please note that the market is closed on Mondays, so on Monday "
    "tours we visit the art gallery instead. Don't forget to drink water — it's going to be thirty-two degrees today."
)

RECIPE = (
    "Today I'll show you how to make baursaks. First, warm a glass of milk and add a spoonful of sugar and the yeast. "
    "Leave it for ten minutes. Then add flour, a pinch of salt and one egg, and mix until the dough is soft. Cover it "
    "and leave it in a warm place for about an hour, until it doubles in size. After that, roll it out, cut it into "
    "small squares and fry them in hot oil until they are golden. Don't make the oil too hot, or the baursaks will "
    "burn outside and stay raw inside."
)

INTERVIEW = (
    "Interviewer: So, Dana, why do you want to work for our company? "
    "Dana: I've used your app for three years, and I like how simple it is. I'd like to help make it even better. "
    "Interviewer: What's your biggest weakness? "
    "Dana: I used to find it hard to say no to extra tasks, and sometimes I worked too late. Now I plan my week and "
    "discuss priorities with my manager. "
    "Interviewer: Good. We can offer a three-month trial period. Can you start on the first of September? "
    "Dana: I'd prefer the fifteenth, if possible — I'm finishing a course until then. "
    "Interviewer: That should be fine."
)

PHARMACY = (
    "Pharmacist: Here's your medicine. Take one tablet three times a day, after meals. "
    "Customer: After meals? Not before? "
    "Pharmacist: After, otherwise it can hurt your stomach. And don't drink coffee for two hours after taking it. "
    "Customer: How long should I take it? "
    "Pharmacist: For seven days, even if you feel better earlier. If you still have a temperature after three days, "
    "see your doctor again. "
    "Customer: How much is it? "
    "Pharmacist: Two thousand four hundred tenge."
)

UNIVERSITY = (
    "Welcome to orientation week. A few practical points. Your student cards will be ready on Wednesday — you can "
    "collect them from the main office on the ground floor, not from the library as it says in your booklet. The "
    "library is open from eight in the morning until ten at night, and on Sundays until six. Wi-Fi is free on "
    "campus; the password will be sent to your university email. Finally, the sports centre offers free trial "
    "classes this week only, so make sure you sign up soon."
)

RADIO = (
    "And now some good news for cyclists. From next month, the city will open a new bike lane along Abay Avenue. "
    "It will be seven kilometres long and separated from cars by a low wall. The project cost eight hundred million "
    "tenge and took a year and a half to complete. Some shop owners on the avenue were worried about losing parking "
    "spaces, but the city has promised to build a car park behind the shopping centre. The official opening will "
    "take place on Saturday at ten a.m."
)

COLLEAGUES = (
    "Zhanna: Have you seen the new office plan? We're all moving to the open space on the fourth floor. "
    "Ruslan: I have. I'm not so sure it's a good idea. I need quiet when I'm writing code. "
    "Zhanna: I see your point, but there will be two quiet rooms you can book. "
    "Ruslan: Only two for forty people? "
    "Zhanna: Fair enough. Maybe we could suggest more. Why don't you write to the manager? "
    "Ruslan: I might. Actually, I've decided to — I'll write to her this afternoon."
)

listening2_q = [
    q(0, "What does Arman want to do?", ["Open a savings account", "Close his account", "Get a loan", "Change his phone number"], listen=BANK),
    q(0, "What is the interest rate?", ["12% a year", "3% a year", "6% a year", "20% a year"], listen=BANK),
    q(0, "For how long must the money be kept to get this rate now?", ["At least six months", "At least three months",
                                                                         "One year", "Until January"], listen=BANK),
    q(2, "What can Arman do only at a branch?", ["Withdraw money", "Add money", "Open the app", "Check the rate"], listen=BANK),
    q(1, "How does Marat feel about science fiction?", ["He doesn't like it much", "It's his favourite genre",
                                                         "He has never seen it", "He thinks it's worth it"], listen=CINEMA),
    q(1, "Why don't they choose the comedy?", ["It has bad reviews", "It starts too late", "Marat has seen it", "Asel hates comedies"], listen=CINEMA),
    q(1, "How does Asel feel about the documentary?", ["She is not very enthusiastic but agrees", "She is very excited",
                                                        "She refuses to go", "She has already seen it"], listen=CINEMA),
    q(0, "When will they meet?", ["At 8:00", "At 8:15", "At 7:45", "At 8:30"], listen=CINEMA),
    q(2, "Where does the tour start?", ["At the old railway station", "At the central mosque", "At the Green Market", "At the art gallery"], listen=TOUR),
    q(0, "How much free time will visitors have at the market?", ["Forty minutes", "Two hours", "Fourteen minutes", "Thirty-two minutes"], listen=TOUR),
    q(2, "What happens on Mondays?", ["The tour visits the art gallery instead of the market", "There is no tour",
                                       "The tour is shorter", "The market opens later"], listen=TOUR),
    q(2, "What does the guide advise?", ["To drink water", "To bring an umbrella", "To buy tickets", "To arrive early"], listen=TOUR),
    q(2, "What do you mix with warm milk first?", ["Sugar and yeast", "Flour and salt", "An egg", "Oil"], listen=RECIPE),
    q(0, "How long should the dough rest in a warm place?", ["About an hour", "Ten minutes", "Two hours", "All night"], listen=RECIPE),
    q(2, "What shape are the baursaks cut into?", ["Small squares", "Circles", "Long strips", "Triangles"], listen=RECIPE),
    q(2, "What happens if the oil is too hot?", ["They burn outside and stay raw inside", "They become too soft",
                                                 "They double in size", "They lose their colour"], listen=RECIPE),
    q(1, "Why does Dana want to work for the company?", ["She likes their app and wants to improve it", "The salary is high",
                                                          "Her friend works there", "The office is near her home"], listen=INTERVIEW),
    q(1, "What was Dana's weakness?", ["She found it hard to refuse extra tasks", "She was often late",
                                        "She didn't like teamwork", "She couldn't plan lessons"], listen=INTERVIEW),
    q(0, "How long is the trial period?", ["Three months", "Three years", "Six months", "One month"], listen=INTERVIEW),
    q(0, "When would Dana prefer to start?", ["On 15 September", "On 1 September", "On 15 October", "Immediately"], listen=INTERVIEW),
    q(2, "How often should the customer take the medicine?", ["Three times a day after meals", "Three times a day before meals",
                                                               "Once a day", "Every two hours"], listen=PHARMACY),
    q(2, "What should the customer avoid for two hours after taking it?", ["Coffee", "Food", "Water", "Sport"], listen=PHARMACY),
    q(2, "When should the customer see the doctor again?", ["If the temperature continues after three days",
                                                            "After seven days", "Tomorrow", "Only if the stomach hurts"], listen=PHARMACY),
    q(0, "How much does the medicine cost?", ["2,400 tenge", "4,200 tenge", "2,040 tenge", "24,000 tenge"], listen=PHARMACY),
    q(2, "Where can students collect their cards?", ["From the main office on the ground floor", "From the library",
                                                     "From the sports centre", "By email"], listen=UNIVERSITY),
    q(0, "Until what time is the library open on Sundays?", ["Six p.m.", "Ten p.m.", "Eight p.m.", "It is closed on Sundays"], listen=UNIVERSITY),
    q(2, "How will students get the Wi-Fi password?", ["By university email", "At the main office", "In the booklet", "From the library"], listen=UNIVERSITY),
    q(2, "Why should students sign up for the sports centre soon?", ["Free trial classes are offered this week only",
                                                                    "There are few places all year", "It closes next week",
                                                                    "The classes are expensive"], listen=UNIVERSITY),
    q(0, "How long is the new bike lane?", ["Seven kilometres", "Seventeen kilometres", "Seventy kilometres", "Eight kilometres"], listen=RADIO),
    q(0, "How long did the project take?", ["A year and a half", "Eight months", "Half a year", "Two years"], listen=RADIO),
    q(1, "Why were some shop owners worried?", ["They might lose parking spaces", "The wall was too high",
                                                 "The project was too expensive", "Cyclists are noisy"], listen=RADIO),
    q(2, "When is the official opening?", ["Saturday at 10 a.m.", "Next month on Monday", "Saturday at 10 p.m.", "Sunday at 10 a.m."], listen=RADIO),
    q(1, "What is Ruslan's first reaction to the open space?", ["He has doubts about it", "He is happy about it",
                                                                 "He doesn't care", "He has already booked a room"], listen=COLLEAGUES),
    q(1, "Why is Ruslan worried?", ["He needs quiet to write code", "He doesn't like the fourth floor",
                                     "He wants his own office", "He has too many meetings"], listen=COLLEAGUES),
    q(0, "How many quiet rooms will there be?", ["Two", "Four", "Forty", "None"], listen=COLLEAGUES),
    q(1, "What does Ruslan decide to do in the end?", ["Write to the manager this afternoon", "Book a quiet room",
                                                       "Work from home", "Nothing"], listen=COLLEAGUES),
]

# ---------------- english-9: словообразование и phrasal verbs ----------------

wordform_sections = [
    section(
        "Существительные и прилагательные", "lesson",
        T(["Из чего", "Суффикс", "Пример"],
          ["глагол → сущ.", "-tion / -sion, -ment, -ance / -ence, -er / -or", "inform → information, agree → agreement, perform → performance, teach → teacher"],
          ["прил. → сущ.", "-ness, -ity, -dom", "happy → happiness, possible → possibility, free → freedom"],
          ["сущ. → прил.", "-ful, -less, -al, -ous, -y", "success → successful, home → homeless, nature → natural, fame → famous, cloud → cloudy"],
          ["глагол → прил.", "-able / -ible, -ive", "accept → acceptable, create → creative"]),
        P("Место в предложении подсказывает часть речи: после артикля — существительное, перед существительным — прилагательное, "
          "при глаголе — наречие."),
    ),
    section(
        "Приставки и наречия", "lesson",
        T(["Приставка", "Значение", "Пример"],
          ["un-, in-, im-, il-, ir-, dis-", "не-", "unfair, invisible, impatient, illegal, irresponsible, dishonest"],
          ["mis-", "неправильно", "misunderstand, misspell"],
          ["re-", "снова", "rewrite, rebuild"],
          ["over- / under-", "слишком / недостаточно", "overcook, underestimate"],
          ["pre- / post-", "до / после", "prepaid, postgraduate"]),
        P("Наречие: прилагательное + **-ly** (`careful → carefully`, `easy → easily`). Исключения: `good → well`, `fast → fast`, `hard → hard`."),
    ),
    section(
        "Phrasal verbs: get, take, put", "lesson",
        T(["Глагол", "Значение"],
          ["get on (with)", "ладить"], ["get over", "оправиться"], ["get rid of", "избавиться"],
          ["take up", "начать заниматься"], ["take over", "взять под контроль"], ["take off", "взлетать, снимать"],
          ["put off", "отложить"], ["put up with", "терпеть"], ["put on", "надеть"]),
    ),
    section(
        "Phrasal verbs: look, come, give, turn", "lesson",
        T(["Глагол", "Значение"],
          ["look up", "найти (в словаре)"], ["look forward to", "ждать с нетерпением"], ["look into", "расследовать"],
          ["come across", "случайно найти"], ["come up with", "придумать"], ["come down with", "заболеть"],
          ["give up", "бросить"], ["give back", "вернуть"], ["turn down", "отклонить, убавить"], ["turn up", "появиться, прибавить"]),
    ),
    section(
        "Шпаргалка", "cheatsheet",
        L("Сущ.: -tion, -ment, -ness, -ity. Прил.: -ful, -less, -ous, -able, -ive. Нареч.: -ly.",
          "Отрицание: un-, in-, im- (перед p, m), il- (перед l), ir- (перед r), dis-.",
          "Значение phrasal verb часто не выводится из частей — учите целиком с примером."),
    ),
]

wordform_q = [
    c(0, "The ___ of the bridge took three years. (BUILD)", ["building", "builder", "built", "build"]),
    c(0, "We were impressed by the ___ of the city. (CLEAN)", ["cleanliness", "cleanly", "cleaner", "cleaning"]),
    c(0, "Her ___ in music started when she was five. (INTEREST)", ["interest", "interesting", "interested", "interestingly"]),
    c(0, "The new rules caused a lot of ___. (CONFUSE)", ["confusion", "confusing", "confused", "confuse"]),
    c(0, "He is a very ___ writer — every book sells millions. (SUCCESS)", ["successful", "successfully", "succeed", "successor"]),
    c(0, "There is no ___ that he will come. (CERTAIN)", ["certainty", "certainly", "certain", "uncertain"]),
    c(0, "Thank you for your ___. (KIND)", ["kindness", "kindly", "kinder", "unkind"]),
    c(0, "It was a ___ decision, and everyone agreed with it. (SENSE)", ["sensible", "sensitive", "senseless", "sensation"]),
    c(0, "Kazakhstan is a ___ country with many nationalities. (CULTURE)", ["multicultural", "cultured", "culturally", "culture"]),
    c(0, "The ___ of the experiment were surprising. (RESULT)", ["results", "resulting", "resulted", "resultant"]),
    c(0, "Our team showed great ___ in the final. (STRONG)", ["strength", "strongly", "stronger", "strengthen"]),
    c(1, "It's ___ to drive through a red light. (LEGAL)", ["illegal", "unlegal", "inlegal", "dislegal"]),
    c(1, "She was very ___ and couldn't wait for the results. (PATIENT)", ["impatient", "unpatient", "inpatient", "dispatient"]),
    c(1, "I'm sorry, I ___ your question. (UNDERSTAND)", ["misunderstood", "ununderstood", "disunderstood", "overunderstood"]),
    c(1, "The teacher asked me to ___ the essay. (WRITE — снова)", ["rewrite", "miswrite", "overwrite", "unwrite"]),
    c(1, "Leaving a child alone at home is ___. (RESPONSIBLE)", ["irresponsible", "unresponsible", "inresponsible", "disresponsible"]),
    c(1, "Don't ___ him — he is smarter than he looks. (ESTIMATE)", ["underestimate", "misestimate", "disestimate", "unestimate"]),
    c(1, "She speaks English ___. (FLUENT)", ["fluently", "fluent", "fluency", "fluentness"]),
    c(1, "He did ___ in the exam and got the highest mark. (GOOD)", ["well", "good", "goodly", "better"]),
    c(1, "The prices rose ___ last month. (DRAMATIC)", ["dramatically", "dramatic", "drama", "dramatize"]),
    c(1, "Most people ___ with the new law. (AGREE)", ["disagree", "unagree", "misagree", "inagree"]),
    c(2, "Do you ___ well with your classmates?", ["get on", "get over", "get rid", "get off"]),
    c(2, "We need to ___ these old newspapers.", ["get rid of", "get over", "get on with", "get up"]),
    c(2, "I've decided to ___ yoga.", ["take up", "take off", "take over", "take after"]),
    c(2, "A big international company ___ the bank last year.", ["took over", "took up", "took off", "took in"]),
    c(2, "Never ___ until tomorrow what you can do today.", ["put off", "put on", "put up", "put away"]),
    c(2, "___ your coat — it's cold outside.", ["Put on", "Put off", "Put up with", "Put away"]),
    c(2, "It took her weeks to ___ the shock.", ["get over", "get on", "get through to", "get by"]),
    c(2, "Please ___ your shoes before you come in.", ["take off", "take up", "take over", "take on"]),
    c(3, "I'm really looking forward ___ you next week.", ["to seeing", "to see", "seeing", "for seeing"]),
    c(3, "I ___ an interesting article while I was searching for something else.", ["came across", "came up with", "came down with", "came over"]),
    c(3, "Who ___ this brilliant idea?", ["came up with", "came across", "came down", "came in"]),
    c(3, "I think I'm ___ a cold — my throat hurts.", ["coming down with", "coming across", "coming up with", "coming over"]),
    c(3, "He ___ smoking last year.", ["gave up", "gave back", "gave in", "gave away"]),
    c(3, "Please ___ the book to the library by Friday.", ["give back", "give up", "give out", "give off"]),
    c(3, "She ___ the job offer because the salary was too low.", ["turned down", "turned up", "turned on", "turned into"]),
    c(3, "Only five people ___ for the meeting.", ["turned up", "turned down", "turned off", "turned over"]),
    c(3, "Could you ___ the music? I'm trying to sleep.", ["turn down", "turn up", "turn over", "turn into"]),
    c(3, "The police are ___ the robbery.", ["looking into", "looking up", "looking forward", "looking after"]),
    c(3, "If you don't know the word, ___ in the dictionary.", ["look it up", "look up it", "look it into", "look into it up"]),
]

# ---------------- english-10: связки, союзы, предлоги ----------------

linking_sections = [
    section(
        "Противопоставление и уступка", "lesson",
        T(["Связка", "Что после", "Пример"],
          ["but", "предложение (в середине)", "It was cold, but we went out."],
          ["however", "новое предложение, запятая", "It was cold. However, we went out."],
          ["although / even though", "подлежащее + глагол", "Although it was cold, we went out."],
          ["despite / in spite of", "существительное или V-ing", "Despite the cold, we went out. In spite of being tired, …"],
          ["whereas / while", "сравнение двух фактов", "I like tea, whereas my sister prefers coffee."]),
    ),
    section(
        "Причина, следствие, цель", "lesson",
        T(["Смысл", "Связки"],
          ["причина", "because + предложение; because of / due to + сущ.; since, as"],
          ["следствие", "so; therefore, as a result, consequently (в начале предложения)"],
          ["цель", "to + V; in order to + V; so that + предложение"]),
        Q("He stayed at home because of the rain. It rained; therefore, the match was cancelled."),
    ),
    section(
        "Добавление, пример, порядок", "lesson",
        L("Добавление: `and`, `also`, `moreover`, `furthermore`, `in addition (to)`, `besides`.",
          "Пример: `for example`, `for instance`, `such as` (+ сущ.).",
          "Порядок и вывод: `firstly`, `then`, `finally`, `in conclusion`, `to sum up`.",
          "Условие: `unless` = if not, `as long as`, `in case` (на случай если)."),
    ),
    section(
        "Предлоги движения и устойчивые сочетания", "lesson",
        T(["Предлог", "Пример"],
          ["into / out of", "She ran into the room. He got out of the car."],
          ["across / through", "We walked across the bridge. The train went through the tunnel."],
          ["along / past", "along the river, walked past the bank"],
          ["up / down", "climb up the hill, go down the stairs"],
          ["by / on / in", "by bus, by car; on foot; in my car (конкретная машина)"]),
        L("arrive **in** a city / **at** a place; get **on** a bus / **into** a car; **on** time (вовремя) / **in** time (заранее, успеть)."),
    ),
    section(
        "Шпаргалка", "cheatsheet",
        L("although + предложение; despite + сущ./V-ing.", "because + предложение; because of + сущ.",
          "however / therefore — в начале предложения с запятой.", "unless = if not.", "by bus, on foot, arrive in Almaty / at the airport."),
    ),
]

linking_q = [
    c(0, "___ it was raining, they went for a walk.", ["Although", "Despite", "However", "Because"]),
    c(0, "___ the rain, they went for a walk.", ["Despite", "Although", "However", "Even though"]),
    c(0, "The hotel was expensive. ___, it was worth every tenge.", ["However", "Although", "Despite", "Because"]),
    c(0, "In spite of ___ tired, she finished the report.", ["being", "she was", "be", "to be"]),
    c(0, "My brother loves football, ___ I prefer chess.", ["whereas", "despite", "because of", "so that"]),
    c(0, "___ he had studied hard, he failed the test.", ["Even though", "In spite of", "Despite of", "However"]),
    c(0, "She is clever ___ lazy.", ["but", "however", "despite", "although of"]),
    c(1, "The flight was delayed ___ fog.", ["because of", "because", "so", "therefore"]),
    c(1, "I didn't go to work ___ I was ill.", ["because", "because of", "due to", "despite"]),
    c(1, "Prices went up. ___, many people stopped buying new cars.", ["As a result", "Because", "Although", "Despite"]),
    c(1, "She studied hard ___ she could get a scholarship.", ["so that", "because of", "therefore", "despite"]),
    c(1, "He went to the bank ___ get some money.", ["to", "for", "so that", "because"]),
    c(1, "The road was closed ___ an accident.", ["due to", "because", "so", "therefore"]),
    c(1, "It was late, ___ we took a taxi.", ["so", "because", "although", "despite"]),
    c(1, "We left early in order ___ the traffic.", ["to avoid", "avoiding", "for avoiding", "that we avoid"]),
    c(2, "The course is cheap. ___, it has excellent teachers.", ["Moreover", "However", "Therefore", "Although"]),
    c(2, "Many fruits, ___ apples and pears, grow in Almaty region.", ["such as", "example", "like as", "such like"]),
    c(2, "You won't pass the exam ___ you study more.", ["unless", "if", "as long as", "in case"]),
    c(2, "Take an umbrella ___ it rains.", ["in case", "unless", "so that", "despite"]),
    c(2, "You can borrow my laptop ___ you bring it back tomorrow.", ["as long as", "unless", "in case", "despite"]),
    c(2, "___ to English, she speaks Korean and Turkish.", ["In addition", "Besides of", "Moreover", "Also"]),
    c(2, "___, I would like to thank everyone who helped us.", ["Finally", "However", "Despite", "Unless"]),
    c(2, "To sum ___, the project was a success.", ["up", "on", "out", "in"]),
    c(3, "She walked ___ the room and sat down.", ["into", "in", "at", "onto"]),
    c(3, "We drove ___ the tunnel.", ["through", "across", "into of", "over of"]),
    c(3, "They walked ___ the river for an hour.", ["along", "into", "through", "out of"]),
    c(3, "Is it far? Can we go there ___ foot?", ["on", "by", "in", "with"]),
    c(3, "I usually go to university ___ bus.", ["by", "on", "in", "with"]),
    c(3, "We arrived ___ Astana late at night.", ["in", "at", "to", "on"]),
    c(3, "What time did you arrive ___ the airport?", ["at", "in", "to", "into"]),
    c(3, "Hurry up and get ___ the bus!", ["on", "in", "into", "at"]),
    c(3, "The train left exactly ___ time.", ["on", "in", "at", "by"]),
    c(3, "We got to the cinema just ___ time to see the beginning.", ["in", "on", "at", "for"]),
    c(3, "He jumped ___ the car and drove away.", ["into", "onto", "on", "at"]),
    c(3, "The cat ran ___ the road.", ["across", "through", "along of", "into of"]),
    q(1, "Choose the correct sentence.", ["Because of the snow, the school was closed.", "Because the snow, the school was closed.",
                                          "Because of it snowed, the school was closed.", "Due to it snowed, the school was closed."]),
    q(0, "Choose the correct sentence.", ["Although she was ill, she came to work.", "Despite she was ill, she came to work.",
                                          "Although of being ill, she came to work.", "However she was ill, she came to work."]),
]

# ---------------- english-11: сложные конструкции ----------------

constr_sections = [
    section(
        "wish / if only", "lesson",
        T(["Сожаление о…", "Форма", "Пример"],
          ["настоящем", "wish + Past Simple (be → were)", "I wish I knew the answer. I wish I were taller."],
          ["прошлом", "wish + Past Perfect", "I wish I had studied harder."],
          ["чужом поведении / раздражение", "wish + would + V", "I wish you would stop talking."]),
        P("`If only` — то же самое, но эмоциональнее: `If only I had more time!`"),
    ),
    section(
        "used to, be used to, would", "lesson",
        T(["Конструкция", "Значение", "Пример"],
          ["used to + V", "прошлая привычка или состояние", "I used to live in Shymkent."],
          ["would + V", "повторяющееся действие в прошлом (не состояние)", "Every summer we would visit my grandparents."],
          ["be used to + V-ing / сущ.", "привык (состояние)", "I'm used to getting up early."],
          ["get used to + V-ing", "привыкать (процесс)", "You'll soon get used to the cold."]),
    ),
    section(
        "have something done, question tags", "lesson",
        P("**have/get + объект + V3** — кто-то делает для нас: `I had my hair cut`, `We're having the flat painted`."),
        T(["Предложение", "Хвостик"],
          ["You are a student,", "aren't you?"],
          ["She doesn't smoke,", "does she?"],
          ["They have finished,", "haven't they?"],
          ["He can swim,", "can't he?"],
          ["I'm right,", "aren't I?"],
          ["Let's go,", "shall we?"]),
        P("Утверждение → отрицательный хвостик, отрицание → положительный. Вспомогательный глагол берём из предложения."),
    ),
    section(
        "so / such, too / enough", "lesson",
        T(["Конструкция", "Пример"],
          ["so + прил./нареч.", "The film was so boring that I left."],
          ["such (a/an) + прил. + сущ.", "It was such a boring film that I left."],
          ["too + прил. (+ to V)", "The box is too heavy to lift."],
          ["прил. + enough (+ to V)", "He isn't old enough to drive."],
          ["enough + сущ.", "We don't have enough time."]),
    ),
    section(
        "Шпаргалка", "cheatsheet",
        L("wish + Past (сейчас), wish + Past Perfect (прошлое), wish + would (раздражение).",
          "used to + V (было раньше) ≠ be used to + V-ing (привык).",
          "have + объект + V3 — сделали для меня.",
          "Хвостик: противоположный знак, тот же вспомогательный; I'm → aren't I.",
          "so + прил., such a + прил. + сущ.; too + прил.; прил. + enough; enough + сущ."),
    ),
]

constr_q = [
    c(0, "I wish I ___ more free time. I'm so busy!", ["had", "have", "will have", "would have had"]),
    c(0, "I wish I ___ to the party yesterday. Everyone says it was great.", ["had gone", "went", "would go", "go"]),
    c(0, "I wish you ___ making that noise!", ["would stop", "stop", "stopped", "had stopped"]),
    c(0, "If only I ___ taller!", ["were", "am", "will be", "be"]),
    c(0, "She wishes she ___ speak French.", ["could", "can", "will", "is able"]),
    c(0, "If only I ___ him the truth. Now it's too late.", ["had told", "told", "would tell", "tell"]),
    c(0, "I wish it ___ raining. I want to go out.", ["would stop", "stops", "stopped already", "has stopped"]),
    c(1, "I ___ live in a village, but now I live in Astana.", ["used to", "am used to", "use to", "was used"]),
    c(1, "Don't worry about me — I'm used to ___ alone.", ["working", "work", "worked", "have worked"]),
    c(1, "It took me a month to get used to ___ on the left.", ["driving", "drive", "drove", "be driving"]),
    c(1, "When I was a child, my grandmother ___ tell me stories every night.", ["would", "was used to", "is used to", "uses to"]),
    c(1, "Did you ___ play football at school?", ["use to", "used to", "using to", "be used to"]),
    c(1, "He isn't used to ___ so early.", ["getting up", "get up", "got up", "gets up"]),
    c(1, "There ___ be a cinema here, but now it's a supermarket.", ["used to", "would", "is used to", "was used"]),
    c(2, "I ___ my car repaired last week.", ["had", "made", "did", "let"]),
    c(2, "We are having our flat ___ next month.", ["painted", "paint", "to paint", "painting"]),
    c(2, "Where do you usually get your hair ___?", ["cut", "cutting", "to cut", "cuts"]),
    c(2, "She is a doctor, ___?", ["isn't she", "is she", "doesn't she", "wasn't she"]),
    c(2, "You don't like coffee, ___?", ["do you", "don't you", "are you", "did you"]),
    c(2, "They have already left, ___?", ["haven't they", "didn't they", "have they", "aren't they"]),
    c(2, "He can't swim, ___?", ["can he", "can't he", "does he", "is he"]),
    c(2, "I'm late, ___?", ["aren't I", "isn't I", "isn't it", "don't I"]),
    c(2, "Let's start the meeting, ___?", ["shall we", "will we", "don't we", "let's we"]),
    c(2, "You went to the concert, ___?", ["didn't you", "weren't you", "haven't you", "did you"]),
    c(3, "The film was ___ boring that we left early.", ["so", "such", "such a", "too"]),
    c(3, "It was ___ hot day that we stayed inside.", ["such a", "so", "so a", "such"]),
    c(3, "The tea is ___ hot to drink.", ["too", "so", "enough", "such"]),
    c(3, "He isn't tall ___ to play basketball.", ["enough", "too", "so", "such"]),
    c(3, "We don't have ___ to buy a new car.", ["enough money", "money enough", "too money", "so money"]),
    c(3, "They are ___ nice people.", ["such", "so", "such a", "too"]),
    c(3, "She spoke ___ quickly that I didn't understand her.", ["so", "such", "too much", "enough"]),
    c(3, "The bag is too heavy for me ___.", ["to carry", "carrying", "carry", "that I carry"]),
    c(3, "Is the water warm ___ for swimming?", ["enough", "too", "so", "such"]),
    c(3, "There were ___ many people that we couldn't find a seat.", ["so", "such", "too", "enough"]),
]

# ---------------- english-12, english-13: словарь ----------------
# Слова записаны таблицей: слово, часть речи, перевод, предложение с пропуском. Из каждого слова получаются
# два вопроса: «что значит» (варианты — переводы слов того же блока) и «вставь слово» (варианты — слова той же
# части речи из других блоков, чтобы в пропуск подходило только одно).


def vocab_topic(blocks):
    """blocks: [(название блока, [(word, pos, ru, sentence), …]), …] → (sections, questions)."""
    sections, qs = [], []
    for b, (title, words) in enumerate(blocks):
        sections.append(section(title, "lesson", T(["Слово", "Перевод", "Пример"],
                                                   *[[w, ru, s.replace("___", w)] for w, _, ru, s in words])))
    sections.append(section("Как учить слова", "cheatsheet",
                            L("Учите слово вместе с примером, а не парой «слово — перевод».",
                              "Повторяйте через день, через три дня и через неделю (интервальное повторение).",
                              "Пройдите тест темы несколько раз: варианты каждый раз в другом порядке.")))
    for b, (title, words) in enumerate(blocks):
        for w, pos, ru, s in words:
            pool = [x for x in words if x[0] != w and x[2] != ru]
            wrong = random.Random("ru:" + w).sample(pool, 3)
            qs.append(q(b, f"What does «{w}» mean?", [ru] + [x[2] for x in wrong]))
    for b, (title, words) in enumerate(blocks):
        for w, pos, ru, s in words:
            pool = [x[0] for bb, (_, ws) in enumerate(blocks) if bb != b for x in ws if x[1] == pos and x[0] != w]
            if len(pool) < 3:  # редкая часть речи: связки берём из своего блока, иначе — любые слова других блоков
                pool += [x[0] for x in words if x[1] == pos and x[0] != w] or                     [x[0] for bb, (_, ws) in enumerate(blocks) if bb != b for x in ws]
            wrong = random.Random("gap:" + w).sample(pool, 3)
            qs.append(c(b, s, [w] + wrong))
    return sections, qs


vocab_b1 = [
    ("Учёба", [
        ("deadline", "n", "крайний срок", "The ___ for the essay is next Monday, so don't be late."),
        ("assignment", "n", "задание", "Our teacher gave us a difficult ___ on statistics."),
        ("degree", "n", "учёная степень, диплом", "She has a ___ in computer science from Narxoz University."),
        ("semester", "n", "семестр", "The autumn ___ starts on the first of September."),
        ("scholarship", "n", "стипендия, грант на обучение", "He won a ___ that pays for his studies abroad."),
        ("lecture", "n", "лекция", "The professor gave a long ___ about databases."),
        ("attend", "v", "посещать", "Students must ___ at least 80% of classes."),
        ("revise", "v", "повторять (материал)", "I need to ___ all the topics before the exam."),
        ("submit", "v", "сдавать, подавать", "Please ___ your application online before Friday."),
        ("graduate", "v", "окончить вуз", "My sister will ___ from university next June."),
        ("enrol", "v", "зачислиться, записаться", "You can ___ on the course until the end of August."),
        ("cheat", "v", "списывать, жульничать", "Anyone who tries to ___ in the exam will be asked to leave."),
        ("mark", "n", "оценка, балл", "She got the highest ___ in the class for her project."),
        ("timetable", "n", "расписание", "According to the ___, we have maths on Tuesdays."),
        ("knowledge", "n", "знания", "This test checks your ___ of English grammar."),
        ("skill", "n", "навык", "Teamwork is an important ___ for any engineer."),
        ("fail", "v", "провалить", "If you ___ the exam, you can take it again in August."),
        ("explain", "v", "объяснять", "Could you ___ this rule again, please? I didn't understand it."),
        ("research", "n", "исследование", "She is doing ___ on artificial intelligence in medicine."),
        ("fluent", "adj", "свободный (о языке)", "After two years in London, he became ___ in English."),
    ]),
    ("Работа", [
        ("salary", "n", "зарплата (ежемесячная)", "Her ___ is paid on the tenth of every month."),
        ("employer", "n", "работодатель", "My ___ pays for my English course."),
        ("employee", "n", "сотрудник", "Every new ___ gets a laptop on the first day."),
        ("colleague", "n", "коллега", "A ___ of mine helped me with the report."),
        ("interview", "n", "собеседование", "I have a job ___ at ten o'clock tomorrow."),
        ("experience", "n", "опыт", "Do you have any ___ of working with clients?"),
        ("hire", "v", "нанимать", "The company plans to ___ twenty new developers this year."),
        ("resign", "v", "уволиться по собственному желанию", "He decided to ___ because he wanted to start his own business."),
        ("promote", "v", "повысить в должности", "If you work hard, they will ___ you to team leader."),
        ("apply", "v", "подавать заявку", "You can ___ for the job on the company website."),
        ("earn", "v", "зарабатывать", "How much does a programmer ___ in Almaty?"),
        ("retire", "v", "выйти на пенсию", "My grandfather plans to ___ at the age of sixty-three."),
        ("schedule", "n", "график, расписание работы", "My work ___ is very busy this week."),
        ("task", "n", "задача", "My first ___ every morning is to answer emails."),
        ("manager", "n", "руководитель", "Ask your ___ if you can take a day off."),
        ("unemployed", "adj", "безработный", "After the factory closed, many people were ___."),
        ("responsible", "adj", "ответственный", "She is ___ for the company's social media accounts."),
        ("part-time", "adj", "с неполной занятостью", "Many students have ___ jobs in cafés."),
        ("meeting", "n", "совещание", "The ___ with the clients lasted three hours."),
        ("career", "n", "карьера", "He started his ___ as a junior analyst."),
    ]),
    ("Город и путешествия", [
        ("luggage", "n", "багаж", "You can take one piece of ___ on board for free."),
        ("passenger", "n", "пассажир", "Every ___ must wear a seat belt."),
        ("destination", "n", "пункт назначения", "Turkey is a popular ___ for Kazakh tourists."),
        ("journey", "n", "поездка, путь", "The train ___ from Almaty to Astana takes about thirteen hours."),
        ("sightseeing", "n", "осмотр достопримечательностей", "We spent the whole day ___ in Istanbul."),
        ("neighbourhood", "n", "район, окрестности", "There are a lot of cafés in my ___."),
        ("traffic", "n", "дорожное движение, пробки", "There is always heavy ___ in the city centre at six p.m."),
        ("crossroads", "n", "перекрёсток", "Turn left at the next ___."),
        ("book", "v", "бронировать", "We need to ___ a hotel room before the holidays."),
        ("cancel", "v", "отменять", "The airline had to ___ the flight because of a storm."),
        ("explore", "v", "исследовать, осматривать", "We rented a car to ___ the mountains around Almaty."),
        ("delay", "v", "задерживать", "Heavy snow can ___ trains for several hours."),
        ("crowded", "adj", "переполненный", "The metro is very ___ in the morning."),
        ("abroad", "adv", "за границей, за границу", "She has never travelled ___."),
        ("fare", "n", "плата за проезд", "The bus ___ is two hundred tenge."),
        ("suburb", "n", "пригород", "They live in a quiet ___ outside the city."),
        ("souvenir", "n", "сувенир", "I bought a small ___ for my mother."),
        ("rent", "v", "снимать, арендовать", "Students often ___ a flat together."),
        ("view", "n", "вид", "Our room had a beautiful ___ of the mountains."),
        ("local", "adj", "местный", "Try the ___ food — it's the best way to know a country."),
    ]),
    ("Здоровье и тело", [
        ("headache", "n", "головная боль", "I've had a terrible ___ since the morning."),
        ("injury", "n", "травма", "The football player missed the match because of a knee ___."),
        ("symptom", "n", "симптом", "A high temperature is a common ___ of flu."),
        ("treatment", "n", "лечение", "The doctor prescribed a ___ for two weeks."),
        ("prescription", "n", "рецепт (врача)", "You can't buy this medicine without a ___."),
        ("diet", "n", "рацион, диета", "A healthy ___ includes vegetables and fruit."),
        ("recover", "v", "выздоравливать", "It took him a month to ___ from the operation."),
        ("cough", "v", "кашлять", "Cover your mouth when you ___."),
        ("sneeze", "v", "чихать", "Pollen makes me ___ every spring."),
        ("exercise", "v", "заниматься спортом", "Doctors recommend that adults ___ at least three times a week."),
        ("hurt", "v", "болеть, причинять боль", "My back starts to ___ if I sit too long."),
        ("swallow", "v", "глотать", "It's hard to ___ when you have a sore throat."),
        ("ill", "adj", "больной", "She stayed at home because she felt ___."),
        ("fit", "adj", "в хорошей форме", "He runs every morning to stay ___."),
        ("tired", "adj", "уставший", "I'm too ___ to go out tonight."),
        ("painful", "adj", "болезненный", "The injection wasn't ___ at all."),
        ("appointment", "n", "запись (к врачу)", "I've made an ___ with the dentist for Thursday."),
        ("ambulance", "n", "скорая помощь", "Call an ___ — he's not breathing!"),
        ("pill", "n", "таблетка", "Take one ___ after breakfast."),
        ("lifestyle", "n", "образ жизни", "A healthy ___ includes enough sleep and sport."),
    ]),
    ("Технологии и медиа", [
        ("device", "n", "устройство", "A smartphone is the ___ we use most often."),
        ("download", "v", "скачивать", "You can ___ the app for free."),
        ("upload", "v", "загружать (в сеть)", "She likes to ___ photos to Instagram."),
        ("password", "n", "пароль", "Never tell anyone your ___."),
        ("update", "v", "обновлять", "Don't forget to ___ your phone's software."),
        ("browse", "v", "просматривать (сайты)", "I like to ___ online shops in the evening."),
        ("delete", "v", "удалять", "If you ___ this file, you can't get it back."),
        ("screen", "n", "экран", "The ___ of my laptop is broken."),
        ("headline", "n", "заголовок (новости)", "The ___ on the front page was about the elections."),
        ("advertisement", "n", "реклама, объявление", "I saw an ___ for a new phone on TV."),
        ("subscriber", "n", "подписчик", "Every new ___ of the channel gets a free e-book."),
        ("reliable", "adj", "надёжный", "Wikipedia is not always a ___ source of information."),
        ("wireless", "adj", "беспроводной", "Do you have ___ headphones?"),
        ("battery", "n", "аккумулятор, батарея", "My phone ___ is almost dead."),
        ("charge", "v", "заряжать", "I need to ___ my phone before we go."),
        ("attachment", "n", "вложение (в письме)", "Please open the ___ and read the contract."),
        ("search", "v", "искать", "I often ___ the internet for cheap tickets."),
        ("online", "adv", "в интернете, онлайн", "More and more people shop ___."),
        ("invention", "n", "изобретение", "The printing press was a great ___."),
        ("software", "n", "программное обеспечение", "This computer comes with all the necessary ___."),
    ]),
]

vocab_b2 = [
    ("Анализ и исследование", [
        ("analyse", "v", "анализировать", "Scientists will ___ the data from the survey."),
        ("assess", "v", "оценивать", "The teacher will ___ your progress at the end of the term."),
        ("estimate", "v", "приблизительно оценивать", "Experts ___ that the project will cost one billion tenge."),
        ("indicate", "v", "указывать, свидетельствовать", "Dark clouds usually ___ that it is going to rain."),
        ("identify", "v", "выявлять, определять", "Doctors were able to ___ the cause of the illness."),
        ("evidence", "n", "доказательства", "There is no ___ that the drug is dangerous."),
        ("hypothesis", "n", "гипотеза", "The experiment was designed to test the ___."),
        ("method", "n", "метод", "This ___ of teaching has been used for years."),
        ("survey", "n", "опрос", "According to a recent ___, most students work part-time."),
        ("sample", "n", "выборка, образец", "The ___ included 500 people of different ages."),
        ("data", "n", "данные", "The ___ was collected over three years."),
        ("conclude", "v", "заключать, делать вывод", "From these results we can ___ that the theory is correct."),
        ("significant", "adj", "значительный, значимый", "The new drug made a ___ difference: patients recovered twice as fast."),
        ("accurate", "adj", "точный", "The clock is very ___: it never loses a second."),
        ("approach", "n", "подход", "We need a new ___ to this problem."),
        ("factor", "n", "фактор", "Price is an important ___ when people choose a phone."),
        ("trend", "n", "тенденция", "There is a growing ___ towards online learning."),
        ("source", "n", "источник", "Always check the ___ of the information."),
        ("theory", "n", "теория", "Einstein's ___ of relativity changed physics."),
        ("objective", "adj", "объективный", "A judge must be ___ and must not take sides."),
    ]),
    ("Изменения и процессы", [
        ("increase", "v", "увеличиваться", "The number of tourists is expected to ___ next year."),
        ("decline", "v", "снижаться", "Sales began to ___ after prices went up."),
        ("fluctuate", "v", "колебаться", "The price of oil tends to ___ from week to week."),
        ("expand", "v", "расширяться", "The company plans to ___ into new markets."),
        ("reduce", "v", "сокращать", "We must ___ the amount of plastic we use."),
        ("emerge", "v", "появляться, возникать", "New problems began to ___ during the project."),
        ("transform", "v", "преобразовать", "The internet will ___ the way we work."),
        ("maintain", "v", "поддерживать, сохранять", "It's important to ___ a healthy weight."),
        ("achieve", "v", "достигать", "She worked hard to ___ her goals."),
        ("require", "v", "требовать", "This job will ___ a lot of patience."),
        ("obtain", "v", "получать, добывать", "You need to ___ a visa before you travel."),
        ("establish", "v", "основывать, устанавливать", "They want to ___ a new school in the village."),
        ("gradual", "adj", "постепенный", "There has been a ___ improvement in his health."),
        ("rapid", "adj", "быстрый, стремительный", "The city has seen ___ growth in recent years."),
        ("consistent", "adj", "последовательный, стабильный", "Her marks have been ___ all year: always between 90 and 95."),
        ("temporary", "adj", "временный", "This is only a ___ solution."),
        ("permanent", "adj", "постоянный", "He is looking for a ___ job, not a summer job."),
        ("outcome", "n", "результат, исход", "Nobody can predict the ___ of the election."),
        ("process", "n", "процесс", "Learning a language is a long ___."),
        ("impact", "n", "влияние, воздействие", "Social media has a huge ___ on young people."),
    ]),
    ("Мнение и аргумент", [
        ("argue", "v", "утверждать, доказывать", "Some experts ___ that homework is not useful."),
        ("claim", "v", "заявлять, утверждать", "Many companies ___ that their products are the best."),
        ("support", "v", "поддерживать", "Most people ___ the new law."),
        ("oppose", "v", "выступать против", "Local residents ___ the plan to build a factory."),
        ("emphasise", "v", "подчёркивать", "The speaker wanted to ___ the importance of education."),
        ("acknowledge", "v", "признавать", "He refused to ___ his mistake."),
        ("criticise", "v", "критиковать", "Critics often ___ films that are too long."),
        ("assume", "v", "предполагать, допускать", "Don't ___ that everyone knows the rules."),
        ("benefit", "n", "польза, выгода", "One ___ of living in the city is good public transport."),
        ("drawback", "n", "недостаток", "The only ___ of this job is the long working hours."),
        ("issue", "n", "проблема, вопрос", "Climate change is a global ___."),
        ("aspect", "n", "аспект", "We discussed every ___ of the plan."),
        ("controversial", "adj", "спорный", "The new law is very ___ and many people disagree with it."),
        ("relevant", "adj", "относящийся к делу", "Your comment is interesting, but it is not ___ to our topic."),
        ("valid", "adj", "обоснованный, действительный", "Your passport is ___ for ten more years."),
        ("crucial", "adj", "решающий, крайне важный", "The first five minutes of the interview are ___."),
        ("whereas", "adv", "тогда как", "Some people love winter, ___ others hate it."),
        ("nevertheless", "adv", "тем не менее", "The task was difficult; ___, we finished it on time."),
        ("furthermore", "adv", "более того", "The flat is cheap; ___, it is close to the metro."),
        ("consequently", "adv", "следовательно", "He missed the bus and ___ was late for work."),
    ]),
    ("Общество и экономика", [
        ("economy", "n", "экономика", "Tourism is important for the country's ___."),
        ("income", "n", "доход", "Her monthly ___ is enough to rent a flat."),
        ("budget", "n", "бюджет", "We have a limited ___ for the party."),
        ("tax", "n", "налог", "Everyone has to pay ___ on their salary."),
        ("poverty", "n", "бедность", "Millions of people still live in ___."),
        ("population", "n", "население", "The ___ of Kazakhstan is about twenty million."),
        ("policy", "n", "политика, курс", "The government introduced a new ___ on education."),
        ("authority", "n", "власть, орган власти", "The local ___ is responsible for the roads."),
        ("citizen", "n", "гражданин", "Every ___ has the right to vote."),
        ("community", "n", "сообщество", "The library is the heart of our ___."),
        ("resource", "n", "ресурс", "Water is a precious ___ in dry regions."),
        ("invest", "v", "инвестировать", "Many companies ___ in renewable energy."),
        ("afford", "v", "позволить себе", "Young families often can't ___ to buy a flat."),
        ("contribute", "v", "вносить вклад", "Everyone should ___ to protecting the environment."),
        ("involve", "v", "вовлекать, включать", "The project will ___ students from five universities."),
        ("affordable", "adj", "доступный по цене", "The city needs more ___ housing."),
        ("urban", "adj", "городской", "More than half of the population lives in ___ areas."),
        ("rural", "adj", "сельский", "Life in ___ areas is quieter than in cities."),
        ("domestic", "adj", "внутренний (о стране)", "The airline flies only on ___ routes."),
        ("sustainable", "adj", "устойчивый, экологичный", "We need ___ ways of producing energy."),
    ]),
    ("Наука и окружающая среда", [
        ("environment", "n", "окружающая среда", "Plastic waste is harmful to the ___."),
        ("pollution", "n", "загрязнение", "Air ___ is a serious problem in big cities."),
        ("emission", "n", "выброс", "Cars are a major source of carbon ___."),
        ("species", "n", "вид (биол.)", "The snow leopard is an endangered ___."),
        ("habitat", "n", "среда обитания", "Forests are the natural ___ of many animals."),
        ("drought", "n", "засуха", "The ___ destroyed most of the crops."),
        ("renewable", "adj", "возобновляемый", "Solar and wind power are ___ sources of energy."),
        ("harmful", "adj", "вредный", "Smoking is ___ to your health."),
        ("protect", "v", "защищать", "We must ___ rare animals from hunters."),
        ("recycle", "v", "перерабатывать", "Please ___ glass bottles — put them in the green container."),
        ("consume", "v", "потреблять", "Old refrigerators ___ a lot of electricity."),
        ("discover", "v", "открывать, обнаруживать", "Scientists hope to ___ a cure for the disease."),
        ("experiment", "n", "эксперимент", "The students carried out an ___ in the lab."),
        ("laboratory", "n", "лаборатория", "The samples were tested in a ___."),
        ("scientist", "n", "учёный", "A ___ must check the results many times."),
        ("climate", "n", "климат", "The ___ of Kazakhstan is continental, with hot summers and cold winters."),
        ("disaster", "n", "катастрофа", "The earthquake was a terrible ___."),
        ("waste", "n", "отходы", "Every family produces a lot of household ___."),
        ("predict", "v", "предсказывать", "It is difficult to ___ the weather a month ahead."),
        ("conserve", "v", "беречь, сохранять", "Bears sleep through the winter to ___ energy."),
    ]),
]

vocab_b1_sections, vocab_b1_q = vocab_topic(vocab_b1)
vocab_b2_sections, vocab_b2_q = vocab_topic(vocab_b2)

total = build(1, "Грамматика и лексика", grammar_sections, grammar_q)
total += build(2, "Чтение (Reading)", reading_sections, reading_q)
total += build(3, "Аудирование (Listening)", listening_sections, listening_q)
total += build(4, "Лексика (Vocabulary)", vocab_sections, vocab_q)
total += build(5, "Грамматика 2", grammar2_sections, grammar2_q)
total += build(6, "Времена: система и практика", tenses_sections, tenses_q)
total += build(7, "Чтение 2: длинные тексты", reading2_sections, reading2_q)
total += build(8, "Аудирование 2", listening2_sections, listening2_q)
total += build(9, "Словообразование и phrasal verbs", wordform_sections, wordform_q)
total += build(10, "Связки, союзы, предлоги", linking_sections, linking_q)
total += build(11, "Сложные конструкции", constr_sections, constr_q)
total += build(12, "Словарь B1: частые слова", vocab_b1_sections, vocab_b1_q)
total += build(13, "Словарь B2: академическая лексика", vocab_b2_sections, vocab_b2_q)
seed.write(sys.argv[1])
print("вопросов:", total)
