# Pachinko boards and play

[Choose a board and drop balls](../../ROADMAP.md#pachinko) offers seven increasingly complex miniature worlds. Each adds a new way for a ball to change its surroundings. All seven are available from the start at every intensity. Names, props and active ball limits are proposed.

| Board | How the ball changes the scene | Active balls |
|---|---|---:|
| 1. Rain Garden | Seven rows of dew-covered pins lead to five flower cups. Each catch opens a blossom. Aim for a whole garden in bloom. | 1 |
| 2. Frog Hollow | Two enormous frogs peer over a forked stream. Their eyes follow the falling ball. Striking a lily pad tips it toward one of two channels. | 2 |
| 3. Clockwork Carnival | A rotating star sends balls through a miniature fairground. Each bell strike advances the Ferris wheel one seat and presents a new exit ramp. | 3 |
| 4. Midnight Express | A ball rolls through a station roof, rings the crossing bell and throws the track switch. The next ball rides a tiny freight train to the selected chute. | 3 |
| 5. Leviathan Reef | A curious sea monster tracks balls through portholes. A pearl dropped into either shell opens the corresponding jaw. A ball swallowed on one side returns through a blowhole above a lower reef. | 4 |
| 6. Cloud Foundry | Balls turn waterwheels in a cutaway mountain. Each wheel fills one side of a balance. When it tips, a bucket carries the next ball across an airship dock and empties into a different peg field. | 5 |
| 7. World on a Turtle | A giant turtle watches a city on its shell. A rooftop strike sends a tram across the city, the tram raises a drawbridge, and the next ball can enter a crystal cavern. A cavern catch wakes a miniature volcano that lifts a new ramp on the skyline. | 6 |

## Play

Tap the rail to drop or drag to aim and release. Show the entry point and first contact. Provide left/right, D-pad and a visible Drop action with confirm. Count carried and hidden balls against the limit. A full rail waits visibly and queues nothing. Keep five shape-marked catch tallies without ending play. Default to Rain Garden. Offer direct board choices on New, with a deliberate reset if replacing a run.

## Model and checks

Start with Rain Garden. Use a fixed simulation tick, gravity, bounded collision substeps and damped circle contacts against pegs and walls. Keep balls independent except for shared props. Resolve simultaneous triggers in stable ball order. A contact fires once on entry. A moving gate cannot close through a ball. Occupied carriers have a bypass and a bounded trip to a lower exit. Show a carried ball through a window or a matching entrance and exit marker. Always leave an open path to a cup, even if the player never drops another ball.

Add one board at a time. Test centered and edge drops over the full rail, blocked and occupied routes, simultaneous arrivals, finite positions, one tally per ball and no tunneling or permanent stalls. Exercise both switch states, each transfer and the complete tram-to-volcano sequence. Compare interrupted runs with uninterrupted ones mid-carry and mid-switch. Close when all seven pass, every ball in a deterministic launch sweep reaches a cup and repeated drops stay responsive at each limit.

## Build 129

All seven boards are playable. The two trigger rows use crossing events. Train and reef alternate arming and carrying, the foundry tips after two same-side arrivals, and the turtle uses a tram, bridge, cavern and raised ramp. Sweeps, dense traffic, transfer ordering, blocked carriers, turtle states and interrupted saves passed deterministic checks. See the [implementation and checks](../../journal/2026-12-16.md#pachinko-and-connect-3).
