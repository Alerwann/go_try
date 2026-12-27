package main

// import "fmt"

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
)

var authorisedColor =[6]string{"Vert","Rouge","Jaune","Bleu","Orange","Blanc"}

func main(){
	
	var secretCode  []string
	var playerCode []string
	var intChoice int
	var nbTry int
	
	hasWin := false

	reader:= bufio.NewReader(os.Stdin)

	for range 4{
		randChoice := rand.IntN(len(authorisedColor))
		secretCode =append(secretCode,authorisedColor[randChoice])
	}

	
	
	for nbTry=1; nbTry<= 12;nbTry++{
		fmt.Printf("Essai numéro : %#v",nbTry)
		fmt.Println()
		playerCode=nil
		
		//saisie de la solution du joueur

		for rang:=range 4{
				
			intChoice =playerChoice(rang, reader)
			playerCode= append(playerCode, authorisedColor[intChoice])
		}


		// vérification des tableaux

		var goodPlace int
		var goodColor int
		var matchedSecret  [4]bool
		var matchedPlayer  [4]bool 
	

		// Bonne place
		for index:=range 4{
			if secretCode[index] == playerCode[index] {
				goodPlace++
				matchedPlayer[index]=true
				matchedSecret[index]=true
				}
			}
		// Bonne couleur

		for i:=range 4{
			if !matchedPlayer[i] {
				for j:=range 4{
				if !matchedSecret[j] && secretCode[j]==playerCode[i]{
					
					goodColor++
					matchedSecret[j]=true
					break
				}
			}}
		}


		if goodPlace==4 {
			hasWin=true
			break
		}else{
			fmt.Printf("Tu as %#v couleurs bien placées\n", goodPlace)
			fmt.Printf("Tu as %#v couleurs bonnes mais mal placées\n", goodColor)
			fmt.Printf("Tes valeurs : %v", playerCode)
			fmt.Println()
			fmt.Println()

		}
	
	}
	if hasWin{
		fmt.Printf("Bravo, tu as gagné en %v\n", nbTry)
	}else{
		fmt.Println("Dommage recommance une partie !")
		fmt.Printf("le bon code était : %v", secretCode)
	}

}

func showChoice(rang int) {
	fmt.Printf("Choisi la couleur pour le rang %v\n", rang+1)
	fmt.Println("Tape 0 pour Vert")
	fmt.Println("Tape 1 pour Rouge")
	fmt.Println("Tape 2 pour Jaune")
	fmt.Println("Tape 3 pour Bleu")
	fmt.Println("Tape 4 pour Orange")
	fmt.Println("Tape 5 pour Blanc")
}

func playerChoice(rang int, reader *bufio.Reader) int{
	
	var intChoice int

	for {	
			showChoice(rang)
			choice, err := reader.ReadString('\n')
			
			if err != nil{
				fmt.Println("Impossible de lire l'entrée")
				continue
			}
			
		var	parsed, error = strconv.Atoi(strings.TrimSpace(choice))
			
			if error != nil ||  parsed>5 ||  parsed<0{
				fmt.Println("Erreur de saisie de choix")
								
			}else 
			{
				intChoice=parsed
				break
			}
		}
		return  intChoice		
			
}