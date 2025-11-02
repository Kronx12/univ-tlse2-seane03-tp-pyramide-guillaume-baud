
Données:
```
taille du sommet = 2
nombre d'etages de la pyramide = 5
```


Raffinage 1:
```
dessiner une pyramide de 5 etages
```

Raffinage 2:
```
dessinerPyramide(nbrEtages):
	étage = 0
	tailleDuCarré = 2
	tant que étage < nbrEtages:
		dessinerCarré de tailleDuCarré
		préparer la position suivante
		augmenter la tailleDuCarré de 2
		incrémenter étage
	
dessiner une pyramide de 5 etages => dessinerPyramide(5)
```

Raffinage 3:
```
dessinerCarré(pTailleDuCarré):
	baisser le stylo
	avancer de pTailleDuCarré
	tourner à droite
	avancer de pTailleDuCarré
	tourner à droite
	avancer de pTailleDuCarré
	tourner à droite
	avancer de pTailleDuCarré
	lever le stylo

preparerPosition():
	tourne à gauche	
	avancer de 1
	tourner à droite
	avancer de 1
	tourner à droite

dessinerPyramide(nbrEtages):
	étage = 0
	tailleDuCarré = 2
	tant que étage < nbrEtages:
		dessinerCarré de tailleDuCarré => dessinerCarré(tailleDuCarré)
		préparer la position suivante => preparerPosition()
		augmenter la tailleDuCarré de 2
		incrémenter étage
	
dessinerPyramide(5)
```

Mise en algorithme:
```
dessinerCarre(pTailleDuCarre):
	baisser le stylo
	avancer de pTailleDuCarre
	tourner à droite
	avancer de pTailleDuCarre
	tourner à droite
	avancer de pTailleDuCarre
	tourner à droite
	avancer de pTailleDuCarre
	lever le stylo

preparerPosition():
	tourne à gauche	
	avancer de 1
	tourner à droite
	avancer de 1
	tourner à droite

dessinerPyramide(nbrEtages):
	etage = 0
	tailleDuCarre = 2
	tant que etage < nbrEtages:
		dessinerCarre(tailleDuCarre)
		preparerPosition()
		tailleDuCarre = tailleDuCarre + 2
		etage = etage + 1

Algorithme Principal:
	dessinerPyramide(5)
```