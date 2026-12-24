# How others keep characters alive

Read on 24 December 2026, to learn and not to copy. No code or prompt text from these projects is used in Eggyplot. Nothing below is built yet.

## What was read

| Source | Read how | Licence |
|---|---|---|
| [OpenCharacters](https://github.com/josephrocca/OpenCharacters), open source, by the developer of Perchance | The code and the docs | MIT |
| [Weld Companion](https://github.com/therealwestninja/weld-companion) | The docs on its Studio and prompt order, not all of the code | MIT |
| [perchance-api](https://github.com/enginestein/perchance-api) | The prompt builder and the README | MIT, but it says its prompt text is reproduced from Perchance |
| [jeffniffer's gist](https://gist.github.com/jeffniffer/b849cb0e94d163354112f0f18c72eb0d) | An automatic reading of the text | None seen, so ideas only |
| [Character Card V2](https://github.com/malfoyslastname/character-card-spec-v2) and [V3](https://github.com/kwaroran/character-card-spec-v3) | The specifications | V2 has no licence file, V3 is MIT |
| [SillyTavern World Info](https://docs.sillytavern.app/usage/core-concepts/worldinfo/) | The documentation | Not used for code |
| [An article on Perchance's limits](https://www.roborhythms.com/perchance-ai-character-chat/) | Second hand | Only an article |

**Not read:** Perchance's own [character chat](https://perchance.org/ai-character-chat) and [DIY API](https://perchance.org/diy-perchance-api) pages. Only a title or a short introduction came through. What is said here about Perchance itself comes from OpenCharacters, which is older, and from the article.

## What they do

**Staying the same person.** Everybody uses the same two places: a description at the very top that is never shortened, and a short *reminder* at the very end, right before the answer. In between lie the conversation and whatever was looked up. V2 cards have a field for the reminder (`post_history_instructions`). Weld's notes say it well: one focused instruction, not a second description.

**Must always and must never.** perchance-api puts them as a list under the description. It is text the model is asked to follow. Nothing checks it afterwards.

**Examples of speech.** V2 cards have a field for them, and Weld advises short turns, kept word for word.

**Lore that wakes up.** In SillyTavern and V2 cards an entry has keywords. When one is mentioned in the last few messages, the entry goes into the prompt. There is a budget, a priority, and in SillyTavern also *sticky* (stays a while) and *cooldown* (stays away a while).

**Choosing memories.** OpenCharacters asks the model for search phrases before each reply, turns them into numbers (embeddings), compares, and lets the first phrase count three times. The least relevant are dropped until the rest fits. That is one more model call for every reply.

**Making memories.** When a conversation gets too long, old messages become a summary and a list of facts. Facts must make sense alone: names, never "he". The gist also throws away a summary that is the same as the last one, and asks again if it runs in circles.

**Who knows what.** Of these, only Weld's Studio does this clearly. A piece of lore is public or known by chosen characters, and a character may believe something that is not true. Memories suggested by the model wait for approval. That is close to what Eggyplot does.

**Repetition.** Mostly asked for in words, or left to a setting in the model.

## Compared with Eggyplot 0.5.5

| | They | Eggyplot |
|---|---|---|
| Description first | Yes | Yes |
| Reminder last | Yes | **No.** In a living scene the end of the prompt is the same for everyone |
| Who knows what | Weld only | Yes, in a living scene. Each is asked alone |
| Secrets and repetition checked by code | No sign of it in what was read | Yes |
| Companies wake up when mentioned | Yes, as lore | Yes, the Satire Bible works like this |
| Memories wake up when mentioned | Yes | **No.** They are chosen by who is there, once, before the scene begins |
| Memories make sense alone | Asked for | **Not asked for** |
| Import of other people's characters | V2 and V3 cards | **No** |
| Works without the network | Partly | Yes |

## Proposals, best first

1. **Memories that wake up.** After each line, ordinary code looks for words from the memories that character has. Trog mentions a cup, and Brian's 47 days come back in his next turn. No extra model call. Stems instead of whole words, as Danish bends them. At most two at a time, and a cooldown, so a joke is not told in every scene. This is *unfinished business* from the roadmap, and cheaper than it looked.
2. **One line at the end.** An optional `remember:` in the character file, placed last: "Grog never says I." One sentence. Small models already read our example lines aloud, so this can backfire. It must be tried in the lab first, with and without, on 2B and 9B.
3. **Memories with names.** Ask for facts that make sense alone. A small change in one prompt.
4. **A few rules that code can check.** `never: I, me, my` for Grog can be checked like a secret is now, with one more try if it fails. Rules that code cannot check stay as text, two or three at most.
5. **Bring in a character card.** V2 and V3 as JSON first, the PNG kind later. Description, speech examples and reminder can be used. Instructions meant to steer the program are left out, and pictures or links are never fetched. Export is easy, but loses secrets and memories, and should.

## Second round: two desktop companions
Read the same evening. Ideas only, no code: [Coopanion](https://github.com/Pal-AI-Lab/Coopanion) is AGPL-3.0, and [Capri](https://github.com/lachydotmcg/capri-desktop) is PolyForm Noncommercial, which cannot be mixed with our GPL. Read in part, not run.

**What they do that we do not**
- **Two lines can be the same in shape.** Capri also refuses a line that opens or ends like a recent one, or brings back the same name, number or pair of words. We compare the letters only, so Brian can tell the time five ways.
- **Tell it what to stay off, as subjects.** Capri lists the newest lines in full, and older ones only as subjects. Shorter, and there is less to copy.
- **A tic has a frequency.** Coo's description says the verbal tic is for once in a stretch of talk, not in every sentence. We give the lines and say nothing about how often.
- **Written as "I".** Coo's personality is the character's own words about itself.
- **Promises in their own place.** Coo keeps promises and unfinished things apart from other notes, and moves old ones to an archive.
- **Every change can be undone.** Coo keeps a history of what it writes, and Capri can undo changes to its memories.
- **A shuffled pile, not a die.** Capri uses each ready-made line once before any comes back.

**Tried on our own saved scenes** (48 scenes, 452 lines, from `lab/`, no new model runs)
- A check on the first two words finds 19 lines more than today's check. By eye, about half are real repeats, such as Brian's clock. The rest is simply how the character talks: "Grog ikke røre". So it needs care: not for openings that are in the character's own file.
- 52 lines, more than one in ten, copy the examples in the character file. In 16 of the 48 scenes it happens twice or more. That is a bigger problem than repetition.

**Two more proposals**
6. **One catchphrase each per scene.** Ordinary code counts lines that copy the character file, and asks for another after the first. "Where panther?" is funny once.
7. **Shape and subjects.** Look at the opening as well as the letters, and give subjects to stay off instead of whole lines.

## Third round: things we had not solved
Christmas Eve, close to midnight. Read in part, not run. [Kazusa](https://github.com/f1yingbanana/kazusa) (Apache 2.0), [Horde Studio](https://github.com/ddkhan24/hordestudio) (no licence file seen, ideas only), [Mimir's Memory Hub](https://github.com/Kronic90/Mimirs-Memory-Hub) (noncommercial, ideas only).

- **They go round in circles.** In Kazusa people *leave*. When the talk repeats itself, a character can lose interest and drift away. We only ever ask who speaks next, never who has had enough.
- **They sound alike.** Kazusa ends the prompt with who the character is, and asks it to look at its own last lines and leave out whatever it keeps saying. The others' words stay theirs.
- **Why "Where panther?" sticks.** Horde Studio puts words to it: a phrase that comes back often enough starts to look like proof of how the character talks. So a repeat is not only dull, it teaches.
- **Memories that bend.** In Mimir the feeling of a memory shifts a little each time it is recalled, and the original is kept beside it. For comedy that is a gift: the cup Grog broke gets bigger every time he tells it, and Brian has the measurements.

## Not for us
- **Perchance as a brain.** perchance-api drives a real browser because direct requests are blocked. It can break any day, and the characters' secrets would leave the house.
- **Asking the model what to remember.** It doubles the calls, and on a small model without a graphics card each one takes many seconds. Keywords first. Embeddings only if keywords turn out not to be enough.
- **Long summaries.** Our scenes are short. It becomes relevant with a hundred meetings.
- **Rules said many times over.** That suits big models. Small ones repeat them.

## Suggested order
6 first. It is small, needs no lab, and hits what we see most. Then 2 in the lab, since it is quick to measure. Then 1 and 3 together with the small world, as both need to know what is being talked about. Then 7, 4 and 5.
