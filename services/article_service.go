package services

import (
	"api-go/database"
	"api-go/models"
	"context"
	"fmt"
)

type ArticleService struct{}

func NewArticleService() *ArticleService {
	return &ArticleService{}
}

func (s *ArticleService) GetArticles(
	ctx context.Context,
	reference, marques, themes, rayons, familles, sousfamilles, collections, promo string,
) ([]models.Article, error) {

	// Requête pour sélectionner toutes les colonnes nécessaires
	// alerte n'est pas renvoyée par get_articles_filtered : jointure sur la clé primaire de articles (codebarre)
	query := `
        SELECT g.*, a.alerte FROM (
        SELECT 
            reference_y2,
            designation,
            code_taille,
            code_couleur,
            taille,
            couleur,
            ref_fourn,
            code_fourn,
            code_marque,
            marque,
            code_theme,
            theme,
            codebarre,
            ean13_y2,
            pole,
            code_rayon,
            code_famille,
            code_sousfamille,
            code_catdouanie,
            code_paysorigine,
            code_composition,
            poidsnet,
            dimension,
            achat_euro,
            vte_euro,
            vte_negoce,
            date,
            collection,
            acheteur,
			code_acheteur,
            code_pole,
            imagename,
            photo_name,
            promo,
            volume,
			calcprart,
			pim,
			ga_comptaarticle
        FROM get_articles_filtered(
            $1, $2, $3, $4, $5, $6, $7, $8
        )
        ) g
        LEFT JOIN articles a ON a.codebarre = g.codebarre
    `

	params := []interface{}{
		nullIfEmpty(reference),
		nullIfEmpty(marques),
		nullIfEmpty(themes),
		nullIfEmpty(rayons),
		nullIfEmpty(familles),
		nullIfEmpty(sousfamilles),
		nullIfEmpty(collections),
		nullIfEmpty(promo),
	}

	fmt.Printf("Appel de la procédure get_articles_filtered avec paramètres: %v\n", params)

	rows, err := database.Query(query, params...)
	if err != nil {
		return nil, fmt.Errorf("erreur lors de l'exécution de la requête: %w", err)
	}
	defer rows.Close()

	var articles []models.Article
	for rows.Next() {
		var article models.Article
		err := rows.Scan(
			&article.ReferenceY2,
			&article.Designation,
			&article.CodeTaille,
			&article.CodeCouleur,
			&article.Taille,
			&article.Couleur,
			&article.RefFourn,
			&article.CodeFourn,
			&article.CodeMarque,
			&article.Marque,
			&article.CodeTheme,
			&article.Theme,
			&article.Codebarre,
			&article.Ean13Y2,
			&article.Pole,
			&article.CodeRayon,
			&article.CodeFamille,
			&article.CodeSousfamille,
			&article.CodeCatdouanie,
			&article.CodePaysorigine,
			&article.CodeComposition,
			&article.Poidsnet,
			&article.Dimension,
			&article.AchatEuro,
			&article.VteEuro,
			&article.VteNegoce,
			&article.Date,
			&article.Collection,
			&article.Acheteur,
			&article.Code_acheteur,
			&article.CodePole,
			&article.Imagename,
			&article.PhotoName,
			&article.Promo,
			&article.Volume,
			&article.Calcprart,
			&article.Pim,
			&article.Ga_comptaarticle,
			&article.Alerte,
		)
		if err != nil {
			return nil, fmt.Errorf("erreur lors du scan de la ligne: %w", err)
		}
		articles = append(articles, article)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("erreur lors de l'itération des lignes: %w", err)
	}

	return articles, nil
}

func nullIfEmpty(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}
