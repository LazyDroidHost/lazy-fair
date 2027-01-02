package fair

import "strings"

// TopQuestion is for Top Answers. The best answer comes first. What it looks for is the order that LazyFair thinks of, not one from a survey.
type TopQuestion struct {
	Text    string
	Answers [][]string // Each with the other ways to say it. The pages show the first one.
}

// topQuestions have a question, and six answers after it. A / is between words for the same thing.
var topQuestions = func() []TopQuestion {
	all := []TopQuestion{}
	for _, line := range strings.Split(strings.TrimSpace(topText), "\n") {
		parts := strings.Split(line, "|")
		q := TopQuestion{Text: parts[0]}
		for _, part := range parts[1:] {
			q.Answers = append(q.Answers, strings.Split(part, "/"))
		}
		all = append(all, q)
	}
	return all
}()

const topText = `
What do people take to the beach?|Towel|Sunscreen/sun cream/suncream/sun lotion/sunblock|Swimsuit/swimwear/bikini/swimming trunks/bathing suit/trunks|Sunglasses/shades|Book/novel/magazine|Ball/beach ball/volleyball
What is usually in a fridge?|Milk|Butter/margarine|Cheese|Eggs|Vegetables/veggies/salad/lettuce|Beer/drinks/soda/cola/juice
Why are people late for work?|Traffic/traffic jam|Overslept/oversleeping/sleeping too long/alarm/alarm clock|Train/public transport/bus/bus was late/late train|Kids/children|Lost keys/keys/car keys|Weather/snow/rain
What do people do right after they wake up?|Look at the phone/check phone/phone/check messages|Go to the toilet/toilet/bathroom/pee|Drink coffee/coffee/make coffee|Shower/take a shower|Brush teeth/teeth|Snooze/go back to sleep/sleep again/stay in bed
What do people order on a pizza?|Cheese/extra cheese/mozzarella|Salami/pepperoni|Mushrooms|Ham|Olives|Pineapple
Which animal would make a terrible pet?|Crocodile/alligator|Lion/tiger|Elephant|Shark|Snake|Skunk
What do people forget when they travel?|Toothbrush|Charger/phone charger/charging cable/cable|Passport/id/ticket|Underwear/socks|Sunscreen/sun cream/suncream/sunblock|Medicine/pills/medication
What do people sing in?|Shower/bathroom|Car|Karaoke bar/karaoke|Church/choir|Concert/stage|Kitchen
What makes a noise at night?|Snoring/partner/snorer|Neighbors/neighbours/party|Dog/barking|Cat|Mosquito/fly|Dripping tap/tap/faucet/water
What do people do when they can't sleep?|Count sheep/sheep|Look at the phone/phone/scroll|Read/read a book/book|Watch TV/tv/television/watch a movie/netflix|Drink something/drink water/drink milk/warm milk/tea|Eat/eat something/snack/midnight snack
What do children ask for again and again?|Sweets/candy/chocolate|Ice cream|Toys/toy/lego|Tablet/phone/tv/video games/screen time|A dog/dog/pet/puppy/cat|A story/story/bedtime story
What is hard to do with cold hands?|Typing/type/text/use a phone/phone|Tie shoes/shoelaces/tie laces|Open a zipper/zipper/zip/buttons|Write/writing|Find keys/unlock the door/keys/open the door|Play the piano/piano/guitar/play an instrument
What do people put in their coffee?|Milk|Sugar/sweetener|Cream/whipped cream|Oat milk/soy milk/almond milk|Cinnamon|Caramel/syrup/vanilla
What is often red?|Strawberry/strawberries|Fire truck/fire engine|Rose/flower|Tomato|Blood|Traffic light/stop sign
What can you hear in a forest?|Birds/bird/birdsong|Wind/leaves/trees|Woodpecker|Stream/river/water|Owl|Footsteps/branches/twigs
What is at every birthday party?|Cake/birthday cake|Presents/gifts|Balloons|Candles|Music/singing/song|Guests/friends/people
What do people buy and hardly ever use?|Gym membership/gym/treadmill/exercise bike/fitness equipment|Books|Clothes/shoes/dress|Kitchen machine/kitchen gadget/juicer/blender/bread maker|Guitar/piano/keyboard/instrument|Camera
What do people do in an elevator?|Look at the phone/phone|Look at the floor/stare at the floor/stare/look at the numbers|Press the button/press buttons/buttons|Look in the mirror/mirror|Say hello/small talk/talk|Hold their breath/fart
Where do people wait the longest?|Doctor/hospital/waiting room/dentist|Airport/plane/security|Government office/town hall/city hall/dmv|Supermarket/checkout/queue/line|Hotline/phone/customer service/on hold|Traffic/traffic jam/car
What do people eat at the cinema?|Popcorn|Nachos|Ice cream|Chocolate|Gummy bears/gummies/sweets/candy|Crisps/chips/potato chips
What does a pirate need?|Ship/boat|Sword/saber|Treasure map/map|Parrot|Eye patch/eyepatch|Rum
What do people lose all the time?|Keys/key|Phone/mobile|Socks/sock|Umbrella|Glasses/sunglasses|Wallet/money/purse
What can you find in every bathroom?|Toilet/toilet paper|Toothbrush/toothpaste|Towel|Soap/shampoo|Mirror|Shower/bathtub/bath
What makes people cry?|Onions/onion|Sad movie/movie/film|Wedding|Breakup/heartbreak/love|Pain/injury|Funeral/death
What does a superhero have?|Cape|Mask|Secret identity/secret|Superpowers/power/strength/flying|Enemy/villain|Tight suit/costume/suit
What do people do on a long train ride?|Look at the phone/phone|Read/book|Sleep/nap|Look out of the window/window|Listen to music/music/podcast/headphones|Eat/snack/sandwich
What can go wrong at a wedding?|Rain/weather|Drunk guest/drunk uncle/alcohol/drunk|Somebody says no/says no/runaway bride/cold feet|Lost rings/ring|Torn dress/dress/stain on the dress|Cake falls/cake
What do people do in the last minute?|Buy presents/presents/christmas presents/gifts|Taxes/tax return|Pack/packing/pack a suitcase|Study/learn/homework/learn for a test|Clean up/clean/tidy up|Buy tickets/book a holiday/tickets
What is yellow?|Banana|Sun|Lemon|Cheese/butter|Duck/rubber duck/chick|Taxi/school bus
What would you take to a desert island?|Knife|Water/drink|Matches/lighter/fire|Book|Friend/partner/husband/wife|Boat
What does a snowman need?|Carrot/nose|Hat/top hat|Scarf|Snow|Buttons/coal/stones|Sticks/arms/broom
What do people do when nobody is watching?|Dance|Sing|Pick their nose/nose/pick nose|Talk to themselves/talk|Eat/eat chocolate/eat from the pot|Walk around naked/naked/take off their clothes
What is in a handbag?|Wallet/purse/money|Keys|Phone/mobile|Tissues/handkerchief|Lipstick/makeup|Chewing gum/gum/mints
What do people like about winter?|Snow|Christmas/presents|Hot chocolate/cocoa/mulled wine/tea|Skiing/sledding/snowboarding/sledge|Fireplace/fire/cozy evenings|Snowman/snowball fight/snowballs
Which sport looks easy, but isn't?|Golf|Curling|Ice skating/figure skating/skating|Darts|Surfing|Bowling
What do neighbors argue about?|Noise/loud music/music|Parking/parking space/car|Hedge/tree/trees/garden|Dog/barking/pets|Trash/garbage/rubbish/bins|Barbecue/smoke/smell
What do people do at a red light?|Look at the phone/phone|Pick their nose/nose|Sing/music/change the radio/radio|Wait/stop|Look at others/look at other drivers/look around|Put on makeup/makeup/check the mirror
What does a good pancake need?|Syrup/maple syrup|Sugar/cinnamon|Nutella/chocolate/chocolate spread|Jam|Fruit/blueberries/banana/strawberries|Butter
What do cats do all day?|Sleep|Eat/beg for food|Knock things over/push things off the table/break things|Scratch/scratch the sofa|Catch mice/hunt/catch birds|Ignore people/judge people/stare
What do people do in a meeting that is too long?|Look at the phone/phone|Doodle/draw|Daydream/dream|Drink coffee/coffee|Yawn/sleep/fall asleep|Look at the clock/clock/watch
`

// TalkCard is for Don't Say It: a word, and what nobody may say to explain it.
type TalkCard struct {
	Word string   `json:"word"`
	Not  []string `json:"not"`
}

var talkCards = func() []TalkCard {
	all := []TalkCard{}
	for _, line := range strings.Split(strings.TrimSpace(talkText), "\n") {
		word, not, _ := strings.Cut(line, ":")
		all = append(all, TalkCard{word, strings.Split(not, ",")})
	}
	return all
}()

const talkText = `
airplane:fly,pilot,airport,wings,travel
alarm clock:wake,morning,ring,time,bed
astronaut:space,moon,rocket,planet,suit
avocado:green,guacamole,toast,stone,fruit
baby:child,small,cry,diaper,born
balloon:air,party,pop,helium,birthday
banana:yellow,fruit,monkey,peel,bent
barbecue:grill,meat,summer,sausage,fire
beach:sand,sea,sun,swim,towel
bee:honey,sting,yellow,fly,flower
bicycle:ride,wheels,pedal,helmet,cycle
birthday:cake,age,party,present,year
bread:bake,butter,toast,slice,flour
bridge:river,cross,over,water,road
butterfly:caterpillar,wings,insect,fly,colorful
cactus:desert,plant,spikes,green,water
camel:desert,hump,animal,water,ride
camping:tent,outside,fire,sleep,nature
candle:wax,light,fire,birthday,burn
castle:king,knight,tower,princess,old
cat:dog,meow,pet,mouse,fur
chess:king,queen,board,game,black
chocolate:sweet,brown,cocoa,bar,milk
Christmas:December,Santa,tree,presents,winter
cinema:movie,popcorn,screen,watch,dark
circus:clown,tent,animals,show,acrobat
coffee:drink,hot,morning,bean,black
computer:keyboard,screen,mouse,internet,work
cow:milk,farm,animal,moo,grass
crocodile:teeth,green,river,animal,alligator
dentist:teeth,doctor,drill,pain,mouth
detective:crime,clue,police,Sherlock,solve
diamond:ring,expensive,stone,jewel,shine
dinosaur:extinct,big,Jurassic,old,reptile
doctor:sick,hospital,medicine,nurse,health
dog:bark,pet,cat,walk,bone
dolphin:sea,smart,swim,fish,jump
dragon:fire,fly,knight,castle,monster
dream:sleep,night,bed,nightmare,wish
Easter:egg,bunny,spring,chocolate,hide
elephant:big,trunk,gray,animal,Africa
elevator:up,down,stairs,floor,button
farmer:cow,field,tractor,animals,food
firefighter:fire,truck,water,hose,red
fireworks:New Year,sky,loud,rocket,colors
fishing:rod,water,hook,catch,lake
flamingo:pink,bird,leg,stand,long
football:ball,goal,team,kick,play
fridge:cold,food,kitchen,milk,freezer
ghost:white,scary,dead,haunted,Halloween
giraffe:neck,tall,animal,Africa,long
glasses:eyes,see,read,wear,nose
guitar:strings,music,play,rock,instrument
hairdresser:cut,hair,scissors,long,style
Halloween:pumpkin,costume,October,trick,scary
hamburger:meat,bun,fries,fast food,cheese
hammer:nail,tool,hit,wood,thumb
headphones:music,ears,listen,loud,wireless
hedgehog:spikes,animal,small,night,ball
helicopter:fly,rotor,pilot,air,land
honey:bee,sweet,bear,sticky,yellow
honeymoon:wedding,travel,couple,married,after
hospital:doctor,sick,nurse,bed,ambulance
hot dog:sausage,bun,mustard,ketchup,eat
ice cream:cold,cone,summer,sweet,vanilla
igloo:snow,ice,house,cold,north
island:water,sea,palm,alone,land
jellyfish:sea,sting,water,animal,transparent
jungle:trees,animals,Tarzan,green,hot
kangaroo:jump,Australia,pouch,animal,baby
karaoke:sing,microphone,song,bar,Japan
key:door,lock,open,car,lose
kitchen:cook,food,room,fridge,eat
library:books,quiet,read,borrow,shelf
lighthouse:sea,ship,tower,light,coast
lightning:thunder,storm,flash,sky,rain
magician:trick,rabbit,hat,wand,card
mermaid:sea,fish,tail,woman,Ariel
mirror:look,glass,see,reflection,wall
money:buy,bank,rich,coin,pay
moon:night,sky,sun,space,round
mosquito:bite,itch,blood,insect,summer
mountain:high,climb,top,ski,snow
mummy:Egypt,pyramid,dead,wrap,bandage
museum:art,old,paintings,visit,history
neighbor:house,next,live,noise,door
octopus:eight,arms,sea,animal,ink
onion:cry,cut,vegetable,layers,smell
orchestra:music,conductor,violin,instruments,classical
parachute:jump,plane,fall,sky,open
parrot:bird,talk,colorful,pirate,repeat
passport:travel,country,photo,border,airport
penguin:bird,black,white,ice,cold
photographer:camera,picture,wedding,click,model
piano:keys,black,white,music,play
picnic:outside,blanket,food,basket,park
pillow:head,sleep,bed,soft,fight
pineapple:fruit,pizza,Hawaii,yellow,sweet
pirate:ship,treasure,parrot,sea,eye patch
pizza:Italy,cheese,round,slice,tomato
police:crime,arrest,thief,car,uniform
popcorn:cinema,corn,movie,salt,sweet
pumpkin:Halloween,orange,vegetable,carve,soup
pyramid:Egypt,triangle,desert,pharaoh,old
rainbow:colors,rain,sun,sky,gold
robot:machine,metal,human,computer,program
rocket:space,moon,fly,astronaut,launch
roller coaster:fast,loop,ride,scream,theme park
sandcastle:beach,build,bucket,sea,wet
sandwich:bread,eat,cheese,lunch,slice
Santa Claus:Christmas,red,beard,presents,reindeer
school:teacher,learn,children,class,homework
selfie:phone,picture,camera,myself,photo
shadow:sun,dark,light,follow,black
shark:sea,teeth,fin,dangerous,fish
shower:water,wash,bathroom,wet,clean
skeleton:bones,body,dead,Halloween,skull
skiing:snow,mountain,winter,slope,cold
sleep:bed,night,tired,dream,eyes
smartphone:call,screen,app,text,mobile
snail:slow,house,shell,slime,garden
snoring:sleep,loud,night,nose,noise
snowman:carrot,winter,cold,build,ball
spaghetti:pasta,Italy,long,tomato,noodles
spider:web,legs,eight,insect,scary
spy:secret,James Bond,agent,hide,watch
submarine:water,under,ship,yellow,dive
suitcase:travel,pack,clothes,wheels,holiday
sunburn:red,skin,hot,beach,cream
supermarket:food,buy,shop,cashier,cart
sushi:fish,rice,Japan,raw,roll
swimming pool:water,swim,chlorine,summer,dive
taxi:car,yellow,drive,pay,city
teacher:school,learn,class,students,homework
television:watch,screen,series,remote,sofa
thief:steal,police,money,night,mask
tooth fairy:teeth,money,pillow,child,lost
toothbrush:teeth,clean,mouth,morning,bathroom
traffic light:red,green,car,stop,street
treasure:gold,pirate,chest,map,find
umbrella:rain,wet,open,weather,hold
unicorn:horse,horn,rainbow,magic,white
vacation:travel,work,summer,beach,hotel
vampire:blood,teeth,Dracula,garlic,night
volcano:lava,hot,mountain,erupt,fire
waiter:restaurant,food,serve,tip,order
wedding:marry,bride,ring,white,love
werewolf:moon,full,wolf,night,human
wind:blow,air,weather,storm,kite
yoga:stretch,relax,mat,India,pose
zebra:stripes,black,white,horse,Africa
zombie:dead,brain,walk,slow,bite
zoo:animals,cage,visit,lion,monkey
`

// spyWords are for Word Spies. They have to fit on a small card, next to many others.
var spyWords = func() []string {
	short := []string{}
	for _, word := range hintWords {
		if !strings.ContainsAny(word, " -") && len([]rune(word)) <= 10 {
			short = append(short, word)
		}
	}
	return short
}()
