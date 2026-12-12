# GIRLBUS · Centro Neon e Università

12 dicembre 2026 · Linea 02 R3 · Due linee giocabili e otto prove

## Stato del progetto

[Apri il gioco su Windows](dist/linea02-r3/girlbus-linea02-r3.exe) · [Pacchetto con guida](dist/linea02-r3/GIRLBUS-Linea02-R3.zip) · [Video R3 con audio](dist/anteprime/GIRLBUS-Linee-R3.mp4) · [Home e comandi R2](dist/anteprime/GIRLBUS-Home-R2.mp4) · [Video del campus R1 con audio](dist/anteprime/GIRLBUS-Universita.mp4) · [Comandi](scripts/LEGGIMI-Linea02.txt)

| Linea | Destinazione | Accesso nella R3 | Anteprima locale |
|---|---|---|---|
| 01 | Centro Neon | Destinazione iniziale di un nuovo profilo | [Ritratti della 01](dist/anteprime/r2-barra01.png) |
| 02 | Università · Atrio del campus | Mappa → Università → Gioca o Prova | [Ritratti della 02](dist/anteprime/r2-barra02.png) · [Quattro prove](dist/anteprime/campus-prove.png) |
| 03 | Spiaggia | Anteprima, sviluppo da decidere | [Lungomare](dist/anteprime/r8-mare.png) |

La R8 resta in `dist/linea01-r8/`. Il suo «Distretto Live» era un bozzetto. Nella R1 la stessa fermata ospita l’università. La selezione sulla [cartina](dist/anteprime/r3-linee-mappa.png) e l’avvio della partita restano due azioni separate.

### Scelte da conservare

- La [home](dist/anteprime/r3-linee-home.png) mostra la linea attiva e i quattro personaggi. Gioca avvia la destinazione visibile. Le frecce spostano la selezione fra le icone. Mappa o Cambia apre la cartina. Sulla cartina il passaggio del mouse mostra la scheda, il clic cambia destinazione e **Gioca** avvia la linea selezionata. Il bus mantiene la livrea scelta.
- Combo e griglia UNI leggono il mouse in quattro settori dello schermo attorno ad Alfredo. Il pannello vicino al personaggio è la posizione predefinita. Spostarlo di lato lascia invariati i comandi. Il gesto relativo descritto nella R4 è superato.
- Conservare i quattro minigiochi della 01. Le immagini generate servono come riferimenti visivi. Gli sprite restano modificabili e rigenerabili con Go.

## Rifinitura delle due linee · R3

**Mira e lettura della scena.** [Il mirino](dist/anteprime/r3-linee-citta-3.png) e il lancio scelgono le stesse persone in ordine di distanza, entro la capienza disponibile. Le parentesi evidenziano i bersagli, il cuore segnala l’intesa e la stella avverte del rischio anche su un Perfect. Il totale include il boss. Le esche hanno un avviso dedicato. Il ritratto selezionato determina la prova.

**Centro Neon.** Emo distingue anticipo e ritardo. La Studentessa indica quando ripartire. Kawaii evidenzia il bonus per la sfiorata. Gyaru mostra quando premere e rilasciare. Le notifiche di premio lasciano spazio alle sequenze. In una corsa normale, dopo il primo boss, con al massimo due cuori la raccolta delle cure è più facile e nelle fasi 2 e 3 i nemici sparano meno spesso. La prima discesa a un cuore in questa fase ricarica Chronos, libera lo spazio vicino ad Alfredo e rallenta i colpi per 2,5 s. Boss Rush e Overdrive conservano la loro difficoltà.

**Università.** Al cambio d’ora suona la campanella e si aprono le porte. Il piano elettrico accompagna il campus. I riflessi sul pavimento anticipano la [navetta](dist/anteprime/r3-linee-0-uscita.png). Le bacheche e le luci dei distributori animano l’atrio. In [pausa](dist/anteprime/r3-linee-pausa.png) trovi i punti di interesse e i progressi del libretto.

**Boss.** Fino alla prima vittoria registrata su ciascuna linea, fra i tre incontri iniziali della città ci sono la Migliore Amica e l’Amante, seguite nel finale dalla Mamma. All’Università sono garantite l’Esaminatrice e la Dirigente, con la Rettrice al quarto incontro. L’Esaminatrice è il boss che richiede il 75%. La Professoressa è il personaggio del quaderno. Nelle rivincite tornano quattro incontri estratti dal gruppo dei sei. Boss Rush li conserva tutti.

**Profilo.** La home ricorda l’ultima linea giocabile selezionata e mantiene il record globale storico. Centro Neon, Università e Boss Rush salvano separatamente punti, miglior serie e vittorie. Le percentuali sotto i ritratti dell’Università sulla cartina riguardano le corse. Le prove libere hanno record propri. Le sfide, le livree e i premi già ottenuti restano disponibili.

**Esplorazione.** In una singola corsa trova i quattro gatti per il titolo **Gattaro Neon** o raccogli i quattro timbri per **Con lode**. Equipaggia il titolo in Sfide. La medaglia sulla cartina è di bronzo con i primi punti, d’argento dopo una vittoria e d’oro con vittoria ed esplorazione completa, anche in due corse diverse.

**Estensione del gioco.** Le regole comuni sono in [lines.go](internal/game/lines.go). Prima di aggiungere la Spiaggia definire il suo identificativo, i quattro ritratti, la modalità delle prove, gli effetti dei potenziamenti e il calendario. Controllare anche la scelta del mondo in [main.go](main.go), i menu e il renderer, che distinguono ancora le due destinazioni. I record sono in [records.go](internal/meta/records.go).

## Linea 02 · Università

**Decisione del 12 dicembre.** La seconda destinazione è l’interno dell’università. La 02 ha quattro incontri, quattro fermate e quattro minigiochi propri. Con quelli di Centro Neon si arriva a otto. Questa decisione aggiorna la destinazione provvisoria della R8 e le precedenti associazioni della Musicista al Club e della Pallavolista alla Spiaggia nel [GDD §5.1](01_GAME_DESIGN_DOCUMENT.md). La Spiaggia rimane un’ipotesi separata.

| Incontro | Gesto del giocatore | Momento culminante |
|---|---|---|
| Musicista | Suonare una breve frase su quattro corsie | L’ultima nota accompagna l’onda musicale |
| Pallavolista | Ricevere, alzare e schiacciare in un breve scambio | La schiacciata chiude l’azione |
| Professoressa | Ricalcare a mano una parola sul quaderno | La prof corregge e assegna il voto |
| Bidello | Spruzzare e passare il panno contro il tempo | Il vetro torna trasparente e rivela il campus |

### Regole della R3

La Linea 02 è disponibile fin dalla prima partita. Apri **Mappa** dalla home e seleziona **02 Università**. Dal biglietto scegli **Gioca** per la corsa o **Prova [P]** per esercitarti. In allenamento clicca una scheda, premi 1–4 o usa la croce e A. Il profilo salva la percentuale migliore per ogni prova libera, separata dai risultati ottenuti in partita. Esc o Start interrompe il tentativo e dalla sala riporta al biglietto o alla pagina del tutorial da cui sei partito.

In corsa scegli la prova con 1–4, rotella o RB. Lancia la fermata su un bersaglio ed entra nel cerchio. Abbinare il personaggio dà un vantaggio nella prova e un cuore all’imbarco. Il tempo dell’atrio si ferma durante il gesto e il risultato. Il minimo è **60%**, elevato al **75%** se è agganciata l’Esaminatrice. La prova superata chiama direttamente il bus. Dopo il risultato Alfredo ha 0,72 secondi di protezione, che salgono a 1,5 s col 100% della Musicista. Dal 90% l’imbarco genera un’onda che libera l’area circostante. Dopo un errore il bersaglio torna libero.

Con **intesa e almeno il 90%** su una fermata senza boss guadagni il **pass diretto**. Entro 8 secondi di azione, ottieni un’intesa con un ritratto diverso e raggiungi la fermata per chiamare il bus senza un’altra prova. Il pass non salta i boss. Il risultato positivo occupa 0,32 s per Musicista e Bidello, 0,49 s per Volley. Restano 0,72 s per la correzione della Professoressa, le prove libere e gli errori. Il [riepilogo](dist/anteprime/r3-linee-vittoria.png) separa il tempo dell’atrio dalla durata con le prove.

| Prova | Durata base | Comandi ed esito |
|---|---|---|
| [Concerto lampo](dist/anteprime/r3-linee-0-87.png) | 3,12 s | Cinque note, 12 frasi senza ripetizione immediata e tre ritmi. Clic sulla corsia o frecce ← ↓ ↑ →, equivalenti a X A Y B. Perfect vale 100, Good 85 e Miss 0. Conta la media. |
| [Tre tocchi](dist/anteprime/r3-linee-1-87.png) | 3,0–3,2 s | Clic, freccia o A all’arrivo della palla nel cerchio per bagher, alzata e schiacciata. Il volo varia. Conta il primo tentativo per ciascun tocco. |
| [Bella copia](dist/anteprime/r3-linee-2-voto.png) | 2,9–4,4 s | Ricalca una fra 14 parole brevi, da «io» a «ciao» e «sole». Durata proporzionale alla guida. Puoi alzare la penna e completare il puntino della i per ultimo. |
| [Una passata e via!](dist/anteprime/r3-linee-3-45.png) | 3,4 s | Premi per spruzzare e trascina il panno sulle macchie. Ci sono quattro disposizioni e cinque tipi di sporco. Il 97% di sporco rimosso chiude la prova al 100% per evitare residui isolati. |

La Professoressa valuta la parte ricalcata una sola volta, sottrae punti per i tratti fuori guida e tiene conto del puntino. Le soglie sono **F sotto il 60%, D dal 60%, C dal 70%, B dall’80%, A dal 90%, A+ dal 95% e A++ dal 98%**. Penna e panno accettano anche movimento + I o stick sinistro + A, con 2,5 s extra al primo uso e 0,65 s ulteriori per le parole con almeno 200 punti guida. In pausa trovi la [guida dedicata](dist/anteprime/webR3-minigames.png).

I quattro boss arrivano dopo 50, 105, 160 e 215 secondi di tempo attivo, con una selezione dedicata fino alla prima vittoria. Le due linee condividono progressi, livree e sfide. Boss Rush e tutorial sul campo rimangono a Centro Neon. I personaggi del campus occupano quattro slot propri sulla barra e riusano le statistiche tattiche di base della 01.

### Direzione artistica e idee originali

Le note seguenti conservano il progetto iniziale di Luca. Per i tempi, le regole e i comandi effettivi della R3 valgono le indicazioni qui sopra.

### L’atrio e l’arrivo del bus

Il grande lucernario proietta strisce di luce oblique sul marmo color crema. Colonne, tavoli da studio, bacheche e divanetti separano le corsie. Le porte scorrevoli a vetri segnano i bordi. Fra una lezione e l’altra si intravedono un manifesto del concerto e lo stendardo della squadra universitaria. Il pavimento resta tenue per far risaltare personaggi e segnali.

Quando si chiama il bus, ai due estremi della corsia si aprono due portali verticali ciano e magenta. Una breve interferenza VHS annuncia l’ingresso. La navetta con la livrea scelta emerge tra le scintille, attraversa l’atrio, raccoglie i passeggeri e sparisce nel secondo portale. I due squarci si richiudono dietro di lei.

Le ZTL diventano zone **Silenzio**, **Aula esami** e **Riservato docenti**. La violazione vale una stella. Nell’area relax ci sono macchinette del caffè e slot. La vigilanza entra dalle porte o dai portali, poi arrivano le barriere d’emergenza e i rinforzi. A cinque stelle il faro dell’elicottero attraversa il lucernario e scorre sul pavimento. Riferimenti originali nel [GDD, §5.2](01_GAME_DESIGN_DOCUMENT.md), nella [guida grafica, §5](03_ART_STYLE_AND_SPRITE_BIBLE.md) e nelle [estensioni tecniche di MapDef](02_TECH_STACK_AND_ARCHITECTURE.md).

### Musicista e Pallavolista

- **Musicista · Palco acustico.** Breve frase originale con quattro corsie, note a tempo e giudizi Perfect, Good e Miss. Il GDD propone 2,5–3,5 secondi di protezione temporanea. Verificare che il gesto segua la musica anche alle velocità ridotte e che si legga bene a volume zero.
- **Pallavolista · Rete rimbalzante.** Sul campo olografico della squadra del campus, il bagher riceve la palla, l’alzata ne disegna l’arco e la schiacciata conclude lo scambio. Rimane disponibile l’alternativa più breve «Muro e schiacciata» del GDD.

### Professoressa · Bella copia

**Idea di Luca.** Compare un quaderno con una sola parola breve da ricalcare, per esempio **ciao**. Si scrive direttamente sopra le lettere guida. La prof valuta quanto il tratto riproduce il modello e assegna subito un voto in lettere, da F ad A++. La Professoressa della 02 è un incontro ripetibile. Il boss «La Professoressa» della 01 conserva il proprio esame e le regole della combo. Resta aperto se rappresentarle come la stessa persona.

**Direzione artistica.** Dalla foto di riferimento di Luca riprendere la riga di base, le linee ausiliarie e il tratteggio del quaderno di calligrafia. Nel gioco basta un riquadro ampio, con carta avorio, righe celesti, margine corallo e un angolo ripiegato. Disegnare lettere morbide e panciute, con curve larghe e pochi incroci. Un pallino luminoso suggerisce l’attacco. Sotto la punta della penna il tratteggio lilla diventa inchiostro blu. Il suono della penna segue il gesto.

**Ritmo e valutazione da provare.** Una parola di 2–4 lettere per tentativo, come «io», «ciao», «luna» o «sole». Tenere premuto e trascinare per circa tre secondi. Permettere di sollevare la penna, riprendere e aggiungere il puntino della i anche alla fine. Alternare le parole evitando ripetizioni immediate. Chiudere appena il modello è completo oppure a tempo scaduto.

La percentuale deve premiare sia la parte di modello coperta sia la precisione del tratto. Accettare un lieve tremolio, contare ogni segmento una sola volta e penalizzare gli scarabocchi fuori guida. Una lettera perfetta su quattro non basta per il voto massimo. La prof cerchia il risultato con una matita rossa, per esempio **96% · A+**. A++ merita una stellina dorata. Con F restano visibili per un istante i tratti mancanti. Il voto sparisce da solo.

### Bidello · Una passata e via!

**Idea di Luca.** Lo schermo si copre di sporco. Bisogna spruzzare il detergente e ripulire in fretta con un panno. La percentuale di pulizia sale in tempo reale fino al termine del conto alla rovescia.

**Direzione artistica.** Sembra che si sia sporcato il vetro davanti alla telecamera. Un’impronta, un anello di caffè e qualche schizzo di gesso richiamano l’atrio. Il Bidello porge uno spruzzino turchese e un panno giallo. La schiuma si raccoglie sul bordo della stoffa. Dietro al gesto ricompaiono il campus e il riflesso del lucernario. L’ultima passata lascia un piccolo luccichio sul vetro e il Bidello fa un cenno d’intesa.

**Ritmo e valutazione da provare.** Al primo tocco parte uno spruzzo largo. Continuando a tenere premuto, il cursore diventa il panno. Il gesto deve essere fluido, con pochi movimenti ampi in circa tre secondi. Il detergente ammorbidisce le macchie, il panno le rimuove. Variare la disposizione mantenendo simili superficie e distanza da percorrere. Tenere tempo e percentuale in primo piano e proteggere Alfredo mentre la visuale è coperta.

Misurare la quota di sporco iniziale effettivamente rimossa. Ripassare su vetro pulito o fermarsi sul posto non assegna punti. Le bolle decorative non contano come sporco. Evitare la caccia all’ultimo pixel isolato. Al 100% la prova termina subito, altrimenti allo scadere appare il risultato raggiunto. In entrambi i casi liberare completamente la visuale prima di riprendere la corsa.

### Criterio di qualità per le quattro prove

Ogni incontro deve riconoscersi dal primo fotogramma e avere un gesto, un suono e una conclusione propri. Usare la stessa cornice grafica per tempo ed esito. Evitare conferme aggiuntive fra tentativi. Verificare più ripetizioni consecutive a 640×360, con mouse, controller, audio spento ed effetti ridotti. Provare la ripresa in un atrio affollato senza danni inevitabili né clic che attivano per errore una seconda azione.

## Cronologia delle revisioni

- Linea 02 R3 · Mira basata sulla capienza, otto prove rifinite, pass diretto, finali di linea, timbri, medaglie e salvataggi distinti. La R2 resta in `dist/linea02-r2/`.

- Linea 02 R2 · Home a icone illustrate e testo, ritratti ricavati dagli sprite e tutorial per entrambe le destinazioni. La mappa e i menu aperti dalla home conservano lo sfondo al tramonto. La selezione della linea dura fino alla chiusura del gioco. La Spiaggia non sostituisce la linea attiva. Nella guida accessibile dalla home, P o Y cambia sezione tra Centro Neon e Università senza modificare la destinazione. Dalla scheda Minigiochi un clic sul personaggio o i tasti 1–4 avviano l’allenamento. In pausa i collegamenti alle prove sono disabilitati. Restano disponibili le build precedenti in `dist/linea02-r1/` e `dist/linea01-r8/`.
- Linea 02 R1 · Università giocabile, quattro nuovi incontri, esercitazioni ripetibili dal biglietto, due portali per la navetta e anteprima dell’atrio. Il titolo e la cartina distinguono le due destinazioni disponibili.

- Ripuliti occhi, frange e cuffie in `tools/cast/main.go`. Il test degli occhi segue le nove pose Emo.
- R8 · Nuova scena `SceneRoutes` raggiungibile da **Mappa delle linee**, frecce o A/D dalla home. Il puntatore mostra il biglietto del quartiere. Il clic sposta il bus con la livrea scelta lungo una curva rossa in 72 tick. Il viaggio può essere interrotto per cambiare fermata. Con Effetti ridotti è immediato. Gioca dalla home continua ad avviare direttamente Centro Neon. La R7 rimane in `dist/linea01-r7/`.
- La carta è disegnata in Go in `internal/ui/atlas.go`. Fermate e animazione sono in `internal/ui/map_picker.go`. Le immagini del biglietto sono in `internal/ui/ticket.go`. Centro Neon viene renderizzato su un mondo separato. Distretto Live (nome provvisorio per la Musicista) e Spiaggia (la proposta già presente nel selettore) sono solo concept.
- R7 · Ultima rifinitura prima della Musicista. Il pannello resta vicino ad Alfredo. Le frecce usano gli stessi settori con un adattamento grafico agli angoli. Un rombo distingue la posizione nella griglia UNI. I messaggi di sfida e reliquia aspettano la fine della fermata e compaiono uno per volta. Le spunte, il suono della combo e il ritorno nel cerchio hanno un feedback dedicato. Il bordo del pannello segnala dove può riapparire un colpo diretto verso Alfredo. Barchette di carta sul canale con gli effetti normali.
- Corretto un comando perso quando una fermata scaduta veniva rimossa durante una combo. Input, simulazione e grafica usano `World.FocusedStop`. Nel primo minuto normale, fino al primo imbarco, le combo con una passeggera agganciata hanno 1,5 s aggiuntivi. Restano invariati allenamento, boss e Boss Rush. La R6 è in `dist/linea01-r6/`.
- R6 · Il pannello di azioni e minigiochi appare vicino ad Alfredo anche per i profili esistenti. Se manca spazio si sposta sopra o di lato. Le frecce della sequenza sono più grandi e una spunta indica i passaggi riusciti. In **Opzioni → Pannello azioni** restano disponibili entrambe le posizioni laterali. Il mouse usa i settori della R5. Anteprime allestite con il renderer in `dist/anteprime/r6-*.png`. R5 conservata in `dist/linea01-r5/`.
- R5 · Combo e griglia UNI usano quattro settori attorno ad Alfredo. La croce rimane interamente visibile vicino ai bordi. Pannello combo regola solo il lato della sequenza. La R4 resta in `dist/linea01-r4/`.
- R4 · La croce direzionale ha un lato fisso configurabile nelle opzioni. Il vecchio valore 1 (attorno alla fermata) ora indica sinistra, 0 indica destra. Gesto relativo con soglia di 5 pixel virtuali e conferma con clic, oppure clic diretto. Test in `internal/input/input_test.go`. R3 conservata in `dist/linea01-r3/`.
- HUD ispirato a `ref/concept-tramonto/gameplay.png`, con cuori, cronometro, stelle e simboli per le fermate. Aggiornati i pannelli condivisi dei menu. Le anteprime `dist/anteprime/r3-*.png` sono scene di controllo del renderer.
- La R2 resta in `dist/linea01-r2/`.

## Da dove ripartire

Apri `dist/linea02-r3/girlbus-linea02-r3.exe`. Nella stessa cartella trovi `GIRLBUS-Linea02-R3.zip` con eseguibile e guida e la sottocartella `web/` per un server HTTP. Il comando PowerShell `./scripts/build_linea02.ps1` rigenera le tre versioni locali. La R8 di Centro Neon rimane in `dist/linea01-r8/`. Per i comandi completi vedi [README](README.md).

Il workspace contiene anche modifiche delle sessioni precedenti. Preservare file modificati e nuovi asset.

## Implementato nella revisione 2

- Guida illustrata e allenamento in cinque passaggi, con bersaglio indicato, tentativi immediati a vuoto, più tempo per la prima combo, caffè al distributore e comando per iniziare la partita. La guida in pausa conserva la corsa.
- Punteggio e avanzamento boss ai lati della barra inferiore. Le battute lasciano visibile il minigioco. Le etichette di mira cercano spazio libero.
- Quattro costumi, sei boss animati, livrea dorata, ritratti e suggerimenti tattici. Anteprima dei premi bloccati in Sfide & skin. Generatore in `tools/cast/` da eseguire con `go run ./tools/cast`.
- Otto facciate differenziate nella zona nord in `internal/render/facades.go`.
- Margine di sicurezza tra gli avvisi di mira e le barre di vita e Chronos. Suggerimenti per Gyaru, tasti riassegnati e controller aggiornati.

## Verifiche svolte sulla R2

`go test -count=1 ./...` e `go vet ./...` superati. Test di pratica con attesa iniziale, lancio a vuoto, imbarco e acquisto dell'espresso alle tre velocità. Corretto lo spostamento dei bersagli causato dall'impulso musicale durante l'allenamento. Verificate le schermate con il renderer di gioco, anche in scene allestite per il controllo visivo.

Anteprime in `dist/anteprime/` — `bor-panorama.png`, `bor-guida.png`, `bor-ritmo.png`, `bor-rettrice.png`, `bor-anteprima.png`, `linea-boss.png`, `linea-costumi.png`.

### Controlli del 12 dicembre

- Superati 89 test standard, `go vet ./...`, `go vet -tags playtest ./internal/game` e `git diff --check`.
- Nel browser con mouse e tastiera completati allenamento, combo, imbarco e acquisto dell'espresso. Avviata una partita normale e verificati pausa, guida, ripresa, cambio fermata e scatto. Dopo le ultime correzioni dei suggerimenti sono stati ricontrollati la schermata della guida, il caricamento dei file via HTTP e la compilazione WebAssembly.
- Con `go test -tags playtest -run TestLinea01Playtest -count=2 -v ./internal/game` la simulazione ha vinto due volte entrambe le modalità usando gli input di gioco sul seme 101. Quattro boss in 493,7 secondi di gioco in modalità normale, sei in 139,5 secondi in Boss Rush. La prova copre la progressione, senza misurare la difficoltà per una persona.
- Verificati integrità e contenuto dello ZIP. L'eseguibile estratto ha aperto una finestra Windows che rispondeva. Rimossi i file temporanei delle anteprime e arrestato il server di prova.

## Verifiche sulla R7

- Superati 106 test principali con `go test -count=1 -tags playtest ./...`, oltre a `go vet -tags playtest ./...` e `git diff --check`. Dieci semi hanno superato la prova del primo imbarco Emo dopo due secondi di esitazione, un errore e quattro direzioni ogni 750 ms.
- In `internal/render/readability_test.go` sono verificate 45.144 combinazioni di posizione e modalità per le frecce, i rispettivi settori e la barra della vita. Contrasto minimo 7,77 a 1 nelle undici coppie opache testate. Non è una misura dei fotogrammi completi. Esaminate 16 scene allestite nel renderer in `dist/anteprime/r7-*.png`, tra cui `folla`, `avvisi`, `estremo`, `fuori` e `uni`.
- Dopo la correzione del comando perso, il vecchio percorso automatico normale senza Chronos ha perso a 202,6 s sul seme 101. Il test aggiornato usa Chronos durante le combo esposte in modalità normale e nella prova Boss Rush con 15 tick tra gli input. Su quel seme ha completato la modalità normale in 495,2 e 494,3 s e Boss Rush in 139,5 e 185,7 s con intervalli di 5 e 15 tick. Sono prove di progressione con input automatici. Altre cadenze provate hanno dato anche sconfitte.
- Controllate le impronte dei file estratti dallo ZIP e la risposta della finestra Windows con profilo temporaneo. WebAssembly compilato con Node. Restano da provare una corsa manuale completa, il controller fisico e una partita nel browser sulla R7.

## Verifiche sulla R8

Superati 108 test principali con il tag playtest, `go vet -tags playtest ./...` e `git diff --check`. Controllati il cambio di destinazione in corsa, il passaggio sui punti, i comandi da tastiera e rotella, il blocco delle anteprime e gli estremi delle curve. Verificati l’avvio da ZIP su Windows e la compilazione WebAssembly. La demo `dist/anteprime/r8-viaggio.mp4` e la GIF omonima usano il renderer di gioco con movimenti del mouse simulati. I video sono senza audio. Nessuna prova fisica del controller.

## Verifiche sulla Linea 02 R1

- Superati 116 test principali con `go test -count=1 -tags playtest ./...`, oltre a `go vet -tags playtest ./...` e `git diff --check`. Sul seme 101 il percorso automatico ha completato il campus con 4 boss, 118 imbarchi e 52.075 punti. La simulazione finale ha richiesto 514 secondi incluse le prove, con 217,5 s sull’orologio dell’atrio. Superate anche le quattro simulazioni di Centro Neon e Boss Rush.
- Verificati i quattro imbarchi, gli errori, la ripresa protetta, la valutazione delle sei parole, i tratti fuori guida, l’avvio senza clic residuo, le ripetizioni in allenamento e le note a tre velocità. Il test di progressione usa comandi automatici. La difficoltà percepita da chi gioca resta da valutare.
- In Edge con mouse e tastiera simulati sono stati verificati home, biglietto, quattro prove libere, tratto sul quaderno, 100% del Bidello, ritorno alla mappa e una prova del Bidello in partita con passaggio del bus, imbarco, ricompensa e pausa. Lo ZIP contiene guida ed eseguibile identici ai file della build. L’eseguibile estratto si è avviato su Windows con profilo temporaneo.
- Il video di circa 30 secondi usa il renderer e il sintetizzatore del progetto, con quattro incontri allestiti e comandi simulati. La musica e gli effetti sono stati miscelati per il video.
- Per ricompilare usa `./scripts/build_linea02.ps1`. Mappa e prove sono in `internal/game/campus.go` e `internal/game/trial.go`. Il disegno è in `internal/render/campus.go` e `internal/render/campus_trials.go`. Le 36 pose si rigenerano con `go run ./tools/cast`.

## Verifiche sulla Linea 02 R2

- 118 test principali superati con il tag playtest, inclusi selezione tramite icone, ritorno dalla Spiaggia, mantenimento della linea in sessione, accesso diretto alle prove e protezione della partita in pausa. Superati anche `go vet -tags playtest ./...` e `git diff --check`. Le simulazioni hanno completato entrambe le linee e Boss Rush.
- Verificati in Edge con input simulati la navigazione a frecce, la cartina, il ritorno alla home con Università selezionata, l’accesso diretto alla Professoressa, il ritorno alla stessa scheda, l’avvio della 02 dalla home, la pausa e l’allenamento della Studentessa. ZIP verificato per confronto dei due file estratti. Eseguibile Windows avviato con profilo temporaneo. Il video R2 mostra il renderer con comandi simulati, senza audio.
- Icone della home in `internal/ui/icons.go`, ritratti delle fermate in `internal/render/portraits.go`, schede in `internal/ui/guide.go`. Per modificare la barra di un’altra linea mantenere lo stesso ordine tra personaggi, tasti, schede di allenamento e riepilogo.

## Verifiche sulla Linea 02 R3

- Superati 126 test principali con `go test -count=1 -tags playtest ./...`, oltre a `go vet -tags playtest ./...` e `git diff --check`. Sul seme 101 le simulazioni hanno completato entrambe le linee e Boss Rush. La prova universitaria ha registrato 124 imbarchi, quattro boss e 56.245 punti in 406 s, di cui 217,9 s nell’atrio.
- Verificati 7.031 lanci a Centro Neon e 8.913 al campus sul seme 101 con il primo livello di capienza, quattro ritratti e bersagli fermi tra previsione e lancio. Nessuna differenza su bersaglio, capienza e intesa nella griglia provata. Test dedicati coprono anche prese multiple, boss e VIP.
- Sui 20 semi 101–120, a parità di strategia automatica di abbinamento e con rotazione dei boss da rivincita, al campus le prove passano da 84,2 a 59,2 per corsa. Il tempo medio nelle prove scende da 315,6 a 209,0 s. L’intervallo mediano tra due prove sale da 2,45 a 3,22 s. Le medie includono le sconfitte. Il pilota con Chronos vince 7 volte su 20 in città, quello con gesti precisi 19 su 20 al campus. Sul seme 106 il pilota in città insiste contro un ostacolo fino al limite della simulazione. Cambiando direzione riesce a proseguire. Le strategie automatiche non misurano la difficoltà percepita da una persona.
- Colpi alla cieca ogni 0,25 s nel Volley, zero successi su 15 sfasamenti. Una sola passata centrale del Bidello senza bonus, 3 successi su 300 contro 293 nella R2. Le due passate guidate del test superano o raggiungono il 90% in tutti i 300 casi. Lo stick simulato completa i 14 tracciati della Professoressa. Verificati anche i puntini e i margini della pagina.
- Verificati caricamento di un profilo di esempio precedente, conservazione del record globale e dei premi, salvataggio dei nuovi dati e rilettura. In Edge con comandi simulati, la linea selezionata e il 100% in allenamento col Bidello sono rimasti dopo la ricarica. Controllati anche tutorial, pausa e cambio linea. Verificati i file estratti dallo ZIP e l’avvio di Windows con profilo temporaneo.
- Il video R3 con audio usa il renderer del gioco, incontri allestiti, comandi simulati e un profilo dimostrativo. La musica e gli effetti del gioco sono stati miscelati per il filmato.

## Prossima sessione

Prima di fissare la difficoltà definitiva, provare una corsa manuale per linea e un controller fisico, soprattutto «sole» e «loro» con lo stick. Valutare la pressione fra primo e terzo boss in città e la frequenza del pass al campus. La Spiaggia resta un’anteprima sulla mappa. La R3 rifinisce le prime due linee.
