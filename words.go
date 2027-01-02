package main

import (
	"slices"
	"strings"
)

// doodleWords are things that one can draw in a minute. One Hint Each uses these and oddWords.
var doodleWords = strings.Split("airplane,alarm clock,anchor,ant,apple,avocado,backpack,balloon,banana,bathtub,beach,bed,bee,bicycle,birthday cake,book,bridge,broccoli,broom,bus,butterfly,cactus,camel,campfire,candle,car,carrot,castle,cat,chair,cheese,chess,cloud,coffee,cookie,crab,crocodile,crown,cup,diamond,dinosaur,dog,dolphin,door,dragon,dream,drum,duck,ear,elephant,envelope,eye,fence,fireworks,fish,flower,football,fork,frog,ghost,giraffe,glasses,glove,grapes,guitar,hamburger,hammer,hat,headphones,heart,hedgehog,helicopter,honey,horse,hospital,hot dog,house,ice cream,igloo,island,jellyfish,key,kite,ladder,lamp,laptop,leaf,lemon,light bulb,lighthouse,lightning,lion,lollipop,magnet,map,mermaid,microphone,monkey,moon,mosquito,mountain,mouse,mushroom,nest,nose,octopus,onion,owl,paintbrush,palm tree,pancakes,parachute,parrot,peacock,pencil,penguin,piano,pig,pineapple,pirate,pizza,popcorn,present,pumpkin,pyramid,queen,rabbit,radio,rainbow,robot,rocket,roller coaster,sandwich,scarf,scissors,shark,sheep,shoe,shower,skateboard,skeleton,sleeping,snail,snake,snowman,sock,spaceship,spider,spoon,squirrel,star,strawberry,submarine,suitcase,sun,sunflower,surfing,sushi,swing,sword,table,taco,teapot,telephone,telescope,tent,tiger,toilet,tomato,tooth,toothbrush,tornado,traffic light,train,treasure,tree,trophy,turtle,umbrella,unicorn,vampire,volcano,waterfall,watermelon,wedding,whale,window,wizard,zebra,zombie", ",")

// oddWords are secret words, by topic. Whoever doesn't know the word still learns the topic.
var oddWords = map[string][]string{
	"Food":                 strings.Split("pizza,sushi,taco,pancakes,chocolate,popcorn,cheese,ice cream,spaghetti,soup,salad,doughnut,hamburger,bread,egg,curry,honey,cake", ","),
	"Fruit and vegetables": strings.Split("banana,pineapple,watermelon,strawberry,potato,carrot,onion,avocado,lemon,tomato,coconut,pumpkin,garlic,grapes", ","),
	"Animals":              strings.Split("elephant,penguin,shark,cat,giraffe,owl,octopus,hedgehog,horse,butterfly,crocodile,monkey,snail,dolphin,chicken,bear,parrot", ","),
	"Places":               strings.Split("beach,airport,hospital,library,supermarket,castle,cinema,zoo,school,gym,hotel,farm,museum,desert,elevator,restaurant,bank", ","),
	"At home":              strings.Split("sofa,shower,fridge,mirror,pillow,broom,candle,lamp,bathtub,kettle,vacuum cleaner,doorbell,stairs,balcony,toaster,towel", ","),
	"Jobs":                 strings.Split("firefighter,dentist,teacher,pilot,chef,farmer,clown,detective,plumber,astronaut,librarian,hairdresser,photographer,magician,judge", ","),
	"Free time":            strings.Split("football,chess,karaoke,camping,yoga,fishing,swimming,skiing,dancing,painting,bowling,gardening,knitting,surfing,tennis,puzzle", ","),
	"On the move":          strings.Split("bicycle,train,submarine,helicopter,skateboard,bus,taxi,rocket,sailing boat,tractor,hot-air balloon,motorcycle,tram,ferry", ","),
	"Parties":              strings.Split("birthday,wedding,Halloween,confetti,fireworks,balloon,costume,cocktail,disco,barbecue,gift,Christmas,invitation,playlist", ","),
}

// unused picks n words that haven't come up for a while. When too few are left, it starts again.
func unused(words []string, used *[]string, n int) []string {
	rest := slices.DeleteFunc(slices.Clone(words), func(word string) bool { return slices.Contains(*used, word) })
	if len(rest) < n {
		rest, *used = slices.Clone(words), nil
	}
	dice.Shuffle(len(rest), func(i, j int) { rest[i], rest[j] = rest[j], rest[i] })
	*used = append(*used, rest[:n]...)
	return rest[:n]
}
