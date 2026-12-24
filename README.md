# Eggyplot

Throw in a few words, get a scene, fix it, keep it, and let the characters remember it.
*Smid et par ord ind, få en scene, ret den, gem den, og lad figurerne huske den.*

**Early version.** English and Danish. The two are written separately, not translated.

## How
1. Start **Ollama** or **LM Studio** with a model. Qwen3.5 9B is the best of those tried. 4B makes many more mistakes, mostly in Danish.
2. Get the zip under [Releases](../../releases), unpack it and run `Eggyplot.exe`. The page opens at `http://127.0.0.1:3691`.
   - **Does Windows block the exe?** Get the python zip instead. With [Python](https://www.python.org/downloads/) 3.9 or newer installed, open a terminal in the folder and write `py eggyplot.py`. On Linux and Mac: `python3 eggyplot.py`.
3. Write an idea, pick who is in it, and press **Write a scene**.

## Living scene
An ordinary scene is written in one go by a brain that knows everything. In a **living scene** each character answers alone, with a private note about today, what they want and what they hide. The others only see what is said and done. It is slower, and the characters keep their secrets. Two to four at a time.

Tick **Show what they are thinking** to see what they did not say.

## The Satire Bible
One company per line, edited on the page or in a text file:

```
real name = name here | slogan | running quirk
Uber Eats = Uber Waits | Your courier is approaching the restaurant. | The same courier has been approaching for three weeks. He seems nice.
```

The brain gets the companies the idea is about, or two at random if there are none. Real names are swapped afterwards, so it does not matter if it forgets. Leave the first part empty for a company that exists only here. It is satire: the companies have nothing to do with it.

## Good to know
- **Save a copy** at the bottom of the page puts everything in one file, for a backup or another computer. In Windows Sandbox, do it before you close the window.
- Characters are ordinary text files in `eggyplot-data/en/figurer` and `eggyplot-data/da/figurer`. Edit them by hand or use them in other programs.
- The brain learns the tone from scenes marked **That was a good one**. Some handwritten ones come with it, and your own count the most.
- The program suggests memories and you decide. Only the characters who were there are told.
- Nothing is sent anywhere but to the brain you turned on yourself. No account and no telemetry.
- Run it on the computer where the brain is. Inside Windows Sandbox it cannot see it.
- The exe is not signed, so Windows may warn about it, and Smart App Control may block it. The Python version is the same program: `parity.py` runs the two side by side and compares their answers.
- A small model writes some nonsense too. That is what the **Change** button is for.

## Dansk
Start Ollama eller LM Studio, kør `Eggyplot.exe`, skriv en idé, og tryk **Skriv en scene**. Sproget skiftes øverst på siden. Blokerer Windows exe-filen, så hent python-zippen, og kør `py eggyplot.py` i stedet. Har du brugt en ældre version, så følger dine figurer, scener og minder med.

Goes with [EggyAI](https://github.com/caffinatedchicken/EggyAI), where the characters get voices. Eggyplot writes the script and works on its own.

GPLv3. Part of BAWK Collective.
