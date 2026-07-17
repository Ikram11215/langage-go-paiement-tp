package main

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

type Payeur interface {
	Payer(montant float64) (string, error)
}

type CarteCredit struct {
	Numero    string
	Titulaire string
	Solde     float64
}

func (c *CarteCredit) Payer(montant float64) (string, error) {
	if c.Solde < montant {
		return "", errors.New("solde insuffisant")
	}
	c.Solde -= montant

	numAffiche := c.Numero
	if len(c.Numero) >= 4 {
		numAffiche = c.Numero[len(c.Numero)-4:]
	}
	return fmt.Sprintf("Transaction CB #%s confirmée", numAffiche), nil
}

// Vérification statique à la compilation
var _ Payeur = &CarteCredit{}

// 3. Implémentation PayPal
type PayPal struct {
	Email string
	Solde float64
}

func (p *PayPal) Payer(montant float64) (string, error) {
	if p.Solde < montant {
		return "", errors.New("solde insuffisant")
	}
	p.Solde -= montant
	return fmt.Sprintf("Paiement PayPal de %.2f€ vers %s", montant, p.Email), nil
}

var _ Payeur = &PayPal{}

type Crypto struct {
	Adresse string
	Solde   float64
	Monnaie string
}

func (c *Crypto) Payer(montant float64) (string, error) {
	montantCrypto := montant / 50000.0
	montantArrondi := math.Round(montantCrypto*1000) / 1000

	if c.Solde < montantArrondi {
		return "", errors.New("solde insuffisant")
	}
	c.Solde -= montantArrondi
	return fmt.Sprintf("Paiement crypto de %.3f %s depuis l'adresse %s", montantArrondi, c.Monnaie, c.Adresse), nil
}

var _ Payeur = &Crypto{}

func ProcesserPanier(payeur Payeur, articles []float64) {
	total := 0.0
	for _, prix := range articles {
		total += prix
	}
	fmt.Printf("\n--- Traitement du panier (Total: %.2f€) ---\n", total)

	switch v := payeur.(type) {
	case *CarteCredit:
		typeCarte := "Inconnue"
		if strings.HasPrefix(v.Numero, "4") {
			typeCarte = "Visa"
		} else if strings.HasPrefix(v.Numero, "5") {
			typeCarte = "Mastercard"
		}
		fmt.Printf("Mode : Carte de crédit %s (Titulaire: %s)\n", typeCarte, v.Titulaire)
	case *PayPal:
		fmt.Printf("Mode : Compte PayPal (%s)\n", v.Email)
	case *Crypto:
		fmt.Printf("Mode : Portefeuille %s\n", v.Monnaie)
	default:
		fmt.Println("Mode : Inconnu")
	}

	resultat, err := payeur.Payer(total)
	if err != nil {
		fmt.Printf(" Erreur : %v\n", err)
	} else {
		fmt.Printf(" Succès : %s\n", resultat)
	}
}

func main() {
	articles := []float64{15.00, 30.50, 4.50}

	cb := &CarteCredit{Numero: "4512345678901234", Titulaire: "Ikram Abid", Solde: 250.0}
	pp := &PayPal{Email: "ikram@gmail.com", Solde: 30.0}
	cryp := &Crypto{Adresse: "0xABC123", Solde: 0.05, Monnaie: "BTC"}

	ProcesserPanier(cb, articles)
	ProcesserPanier(pp, articles)
	ProcesserPanier(cryp, articles)
}
