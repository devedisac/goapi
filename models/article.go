package models

import "database/sql"

type Article struct {
	ReferenceY2      sql.NullString `json:"reference_y2"`
	Designation      sql.NullString `json:"designation"`
	CodeTaille       sql.NullString `json:"code_taille"`
	CodeCouleur      sql.NullString `json:"code_couleur"`
	Taille           sql.NullString `json:"taille"`
	Couleur          sql.NullString `json:"couleur"`
	RefFourn         sql.NullString `json:"ref_fourn"`
	CodeFourn        sql.NullString `json:"code_fourn"`
	CodeMarque       sql.NullString `json:"code_marque"`
	Marque           sql.NullString `json:"marque"`
	CodeTheme        sql.NullString `json:"code_theme"`
	Theme            sql.NullString `json:"theme"`
	Codebarre        sql.NullString `json:"codebarre"`
	Ean13Y2          sql.NullString `json:"ean13_y2"`
	Pole             sql.NullString `json:"pole"`
	CodeRayon        sql.NullString `json:"code_rayon"`
	CodeFamille      sql.NullString `json:"code_famille"`
	CodeSousfamille  sql.NullString `json:"code_sousfamille"`
	CodeCatdouanie   sql.NullString `json:"code_catdouanie"`
	CodePaysorigine  sql.NullString `json:"code_paysorigine"`
	CodeComposition  sql.NullString `json:"code_composition"`
	Poidsnet         sql.NullString `json:"poidsnet"`
	Dimension        sql.NullString `json:"dimension"`
	AchatEuro        sql.NullString `json:"achat_euro"`
	VteEuro          sql.NullString `json:"vte_euro"`
	VteNegoce        sql.NullString `json:"vte_negoce"`
	Date             sql.NullString `json:"date"`
	Collection       sql.NullString `json:"collection"`
	Acheteur         sql.NullString `json:"acheteur"`
	Code_acheteur    sql.NullString `json:"code_acheteur"`
	CodePole         sql.NullString `json:"code_pole"`
	Imagename        sql.NullString `json:"imagename"`
	PhotoName        sql.NullString `json:"photo_name"`
	Promo            sql.NullBool   `json:"promo"`
	Volume           sql.NullString `json:"volume"`
	Calcprart        sql.NullString `json:"Calcprart"`
	Pim              sql.NullBool   `json:"Pim"`
	Ga_comptaarticle sql.NullString `json:"Ga_comptaarticle"`
	Alerte           sql.NullString `json:"alerte"`
}

// Helper pour convertir sql.NullString en string
func NullStringToString(ns sql.NullString) string {
	if ns.Valid {
		return ns.String
	}
	return ""
}

type ArticleData struct {
	ReferenceY2      string            `json:"reference_y2"`
	Designation      string            `json:"designation"`
	CodeTaille       string            `json:"code_taille"`
	CodeCouleur      string            `json:"code_couleur"`
	Taille           string            `json:"taille"`
	Couleur          string            `json:"couleur"`
	RefFourn         string            `json:"ref_fourn"`
	CodeFourn        string            `json:"code_fourn"`
	CodeMarque       string            `json:"code_marque"`
	Marque           string            `json:"marque"`
	CodeTheme        string            `json:"code_theme"`
	Theme            string            `json:"theme"`
	Codebarre        string            `json:"codebarre"`
	Ean13Y2          string            `json:"ean13_y2"`
	Pole             string            `json:"pole"`
	CodeRayon        string            `json:"code_rayon"`
	CodeFamille      string            `json:"code_famille"`
	CodeSousfamille  string            `json:"code_sousfamille"`
	CodeCatdouanie   string            `json:"code_catdouanie"`
	CodePaysorigine  string            `json:"code_paysorigine"`
	CodeComposition  string            `json:"code_composition"`
	Poidsnet         string            `json:"poidsnet"`
	Dimension        interface{}       `json:"dimension"`
	AchatEuro        string            `json:"achat_euro"`
	VteEuro          string            `json:"vte_euro"`
	VteNegoce        string            `json:"vte_negoce"`
	Date             string            `json:"date"`
	Collection       string            `json:"collection"`
	Acheteur         string            `json:"acheteur"`
	Code_acheteur    string            `json:"code_acheteur"`
	CodePole         string            `json:"code_pole"`
	Imagename        string            `json:"imagename"`
	PhotoName        string            `json:"photo_name"`
	Promo            interface{}       `json:"promo"`
	Volume           interface{}       `json:"volume"`
	Calcprart        string            `json:"calcprart"`
	Pim              interface{}       `json:"pim"`
	Ga_comptaarticle string            `json:"ga_comptaarticle"`
	Alerte           string            `json:"alerte"` // « username-niveau-description », vide si aucune alerte
	Stock            map[string]string `json:"stock"`
	Repart           map[string]string `json:"repart"`
	PrixPromo        string            `json:"prix_promo"`
	TypePromo        string            `json:"type_promo"`
}

type ColorMetadata struct {
	CodeCouleur string `json:"code_couleur"`
	Couleur     string `json:"couleur"`
	CodeTheme   string `json:"code_theme"`
	ReferenceY2 string `json:"reference_y2"`
	Codebarre   string `json:"codebarre"`
}

type TailleMetadata struct {
	CodeTaille  string `json:"code_taille"`
	Taille      string `json:"taille"`
	CodeTheme   string `json:"code_theme"`
	ReferenceY2 string `json:"reference_y2"`
	Codebarre   string `json:"codebarre"`
}

type EAN13Metadata struct {
	CodeTaille  string `json:"code_taille"`
	Taille      string `json:"taille"`
	CodeTheme   string `json:"code_theme"`
	ReferenceY2 string `json:"reference_y2"`
	CodeCouleur string `json:"code_couleur"`
	Couleur     string `json:"couleur"`
	Codebarre   string `json:"codebarre"`
	Ean13Y2     string `json:"ean13_y2"`
}

type ArticlesResponse struct {
	Articles          map[string]map[string]map[string]map[string]ArticleData `json:"articles"`
	ColorsToAdd       []ColorMetadata                                         `json:"colorsToAddTab"`
	TaillesToAdd      []TailleMetadata                                        `json:"taillesToAddTab"`
	CouleursTab       []string                                                `json:"couleursTab"`
	Ean13Tab          []EAN13Metadata                                         `json:"ean13Tab"`
	TotalArticles     int                                                     `json:"totalArticles"`
	TotalCodeArticles int                                                     `json:"totalCodeArticles"`
	CodesIntrouvables []string                                                `json:"codesIntrouvables,omitempty"` // recherche codebarres : codes absents de la base
}
