Go package dzf/singapore (folder singapore). Integer tile kind 0..8 bamboo, 9..17 characters, 18..26 dots in rank order, 27..30 E S W N, 31..33 red green white, 34..37 seasons 38..41 plants 42..45 cat rat rooster centipede. Use []int not bytes. API below with JSON lowerCamelCase for every field. Empty arrays may be null. Seats 0..3 E S W N.
Settings{Min,Cap,Stake int; Split,Flowers,Animals,Instant bool} (cap 0 uncapped)
Default() Settings
Wall(seed int64) []int
New(wall []int, settings Settings) *Game
Game JSON round trips server state. g.View(seat int) View
View{Phase string; Turn,Remaining,Last,From,Drawn int; Hand []int; Choices []Action; Seats [4]Seat; Ledger []Transfer; Winners []Winner}
Phase turn/claim/rob/end. Turn active seat or discarder. Last latest discard or rob tile, From source, Drawn index in Hand, -1 absent. Hand in deal order. Choices private only, exclude when already answered.
Action{Kind string; Tile int; Tiles []int} Kind discard/chow/pong/kong/added/concealed/win/pass. Tile index in Hand for discard, kind otherwise. Tiles full meld. 
Seat{Count,Net int; Discards,Bonus []int; Melds []Action}
Transfer{From,To,Amount int; Reason string}
Winner{Seat,Tai int; Breakdown []string; Hand []int}
g.Apply(seat, choice int) error (index into Choices, validate)
Bot(v View) int (choice index)
Web /ws sends full snapshot JSON {code,token,you,players:[{name,look,bot,away,reserve,session}],host:number,settings,game:View|null,decision:number,deadline:number,now:number,round:number}. reserve milliseconds, deadline Unix ms excludes reserve. Errors {error:string}. Client sends {type:'create'|'join',code?,token?,name?,look?:0..3,seat?:0..3} token replaces name on rejoin. Then {type:'settings',settings} or {type:'deal',decision} or {type:'play',decision,choice:number} or {type:'away',away:boolean}. Decision stays same across simultaneous claim responses. Emote {type:'emote',look:0..3} broadcasts {emote:number,seat:number}. Bots named Auntie May, Uncle Tan, Jo, Kit looks 0..3.
