# /// script
# requires-python = ">=3.11"
# dependencies = ["pillow>=11"]
# ///
"""Downloads the pictures from Microsoft's Fluent Emoji (MIT license) and makes small WebP files of them in web/img/.

The pictures are in this repository, so this only has to run again after a change of the lists: uv run scripts/fetch-images.py
"""
import io
import json
import pathlib
import urllib.parse
import urllib.request
from concurrent.futures import ThreadPoolExecutor

from PIL import Image

REPO = "microsoft/fluentui-emoji"
OUT = pathlib.Path(__file__).resolve().parent.parent / "web" / "img"

AVATARS = """Fox, Panda, Koala, Lion, Tiger face, Frog, Monkey face, Penguin, Owl, Unicorn, Octopus, Crab, Sloth, Hedgehog, Bear,
Pig face, Cow face, Hamster, Rabbit face, Cat face, Dog face, Front-facing baby chick, Turtle, T-rex, Spouting whale, Dolphin, Lobster,
Flamingo, Parrot, Raccoon, Otter, Llama, Dragon face, Robot, Ghost, Alien, Clown face, Snowman, Jack-o-lantern, Honeybee, Snail,
Butterfly, Blowfish, Shark, Beaver, Mouse face, Wolf, Dodo, Mammoth, Bat, Seal, Skunk, Peacock, Giraffe, Zebra, Hippopotamus, Moose,
Sauropod, Squid, Lady beetle"""

TEAMS = """Taco, Pizza, Pineapple, Doughnut, Avocado, Hot pepper, Cupcake, Popcorn, Watermelon, Sushi, Croissant, Banana, Cheese wedge,
Cherries, Cookie, Hamburger, Ice cream, Lollipop, Mushroom, Carrot, Broccoli, Pretzel, Coconut, Waffle, Pancakes, Bubble tea, Dumpling,
Peach, Tomato, French fries, Shortcake, Potato"""

THINGS = """Ferris wheel, Circus tent, Roller coaster, Carousel horse, Balloon, Confetti ball, Party popper, Trophy, 1st place medal,
2nd place medal, 3rd place medal, Crown, Crystal ball, Bullseye, Bell, Bellhop bell, Police car light, Game die, Wrapped gift, Santa claus, Christmas tree,
Snowflake, Sparkles, Glowing star, Star, Rainbow, Cloud, Sun with face, Rocket, Key, Locked, Unlocked, Warning, Link, Waving hand, Hourglass not done,
Megaphone, Brain, Red question mark, Thinking face, Loudly crying face, Admission tickets, Ticket, Rock, Scissors, Page facing up, Collision,
Strawberry, Lemon, Blueberries, Kiwi fruit, Scroll, Stopwatch, Check mark button, Cross mark, Partying face, Sleeping face, Hot dog,
Slot machine, Magic wand, Top hat, Kite, Fireworks, Eyes, Pencil, Wastebasket, Speaker high volume, Muted speaker, Shuffle tracks button,
Busts in silhouette, Full moon face, Deer, Socks, Jar, Abacus, Memo, Flying saucer, Microphone, Handshake, Crossed swords, Mobile phone, Zzz, Ribbon,
Teddy bear, Candy, Duck, Goat, Sleepy face, Nerd face, Exploding head, Face screaming in fear, Smiling face with sunglasses, Zany face, Shushing face,
Artist palette, Paintbrush, Crayon, Framed picture, Lying face, Smiling face with halo, Face with monocle, Ballot box with ballot, Bar chart, Raising hands,
Pool 8 ball, Input numbers, Disguised face, Ninja, Ewe, Magnifying glass tilted left, Balance scale, Left-right arrow, Knot, Flexed biceps, Speech balloon, Clipboard,
Hot beverage, Teacup without handle, Beach with umbrella, Snow-capped mountain, Books, Clapper board, Sunrise, Night with stars, Bicycle, Automobile, Tent, Hotel,
Chocolate bar, Airplane, Locomotive, Soccer ball, Video game, Guitar, Musical keyboard, Cooked rice, Spaghetti, Soft ice cream, Coin, Light bulb, Birthday cake, Umbrella with rain drops, House, Castle,
Dog, Cat, Dragon"""


def names(text):
    return [name.strip() for name in text.replace("\n", " ").split(",")]


def get(url):
    with urllib.request.urlopen(url, timeout=60) as answer:
        return answer.read()


def main():
    tree = json.loads(get(f"https://api.github.com/repos/{REPO}/git/trees/main?recursive=1"))["tree"]
    found = {}
    for entry in tree:
        parts = entry["path"].split("/")
        # Hands have a folder for each skin tone. "Default" is the yellow one.
        if parts[0] == "assets" and "3D" in parts and entry["path"].endswith(".png") and (len(parts) == 4 or parts[2] == "Default"):
            found[parts[1].lower()] = entry["path"]

    jobs = []
    for folder, text, size in (("a", AVATARS, 192), ("t", TEAMS, 160), ("i", THINGS, 224)):
        (OUT / folder).mkdir(parents=True, exist_ok=True)
        for old in (OUT / folder).glob("*.webp"):
            old.unlink()
        for name in names(text):
            jobs.append((folder, size, name, found[name.lower()]))

    def make(job):
        folder, size, name, path = job
        picture = Image.open(io.BytesIO(get(f"https://raw.githubusercontent.com/{REPO}/main/{urllib.parse.quote(path)}"))).convert("RGBA")
        picture.thumbnail((size, size), Image.LANCZOS)
        picture.save(OUT / folder / (name.lower().replace(" ", "-") + ".webp"), quality=84, method=6)

    with ThreadPoolExecutor(12) as pool:
        list(pool.map(make, jobs))
    print(len(jobs), "pictures")


main()
