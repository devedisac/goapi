package services

import (
	"api-go/database"
	"api-go/models"
	"context"
	"database/sql"
	"fmt"

	"github.com/lib/pq"
)

type ArticleService struct{}

func NewArticleService() *ArticleService {
	return &ArticleService{}
}

func (s *ArticleService) GetArticles(
	ctx context.Context,
	reference, marques, themes, rayons, familles, sousfamilles, collections, promo, alerte string,
) ([]models.Article, error) {

	// Requête pour sélectionner toutes les colonnes nécessaires
	// alerte et p_alerte ($9) : version de get_articles_filtered de goapi/sql/get_articles_filtered.sql
	query := `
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
			ga_comptaarticle,
			alerte
        FROM get_articles_filtered(
            $1, $2, $3, $4, $5, $6, $7, $8, $9
        )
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
		alerte == "true", // p_alerte : true = seulement les articles en alerte
	}

	fmt.Printf("Appel de la procédure get_articles_filtered avec paramètres: %v\n", params)

	rows, err := database.Query(query, params...)
	if err != nil {
		return nil, fmt.Errorf("erreur lors de l'exécution de la requête: %w", err)
	}
	defer rows.Close()

	return scannerArticles(rows)
}

func nullIfEmpty(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

// GetArticlesParCodes : références dont un code-barres ou un EAN13 est exactement dans la liste
// (toutes leurs tailles et couleurs, comme la recherche par référence).
// Mêmes colonnes et jointures que get_articles_filtered (goapi/sql/get_articles_filtered.sql) :
// à garder identiques si la fonction SQL change.
func (s *ArticleService) GetArticlesParCodes(ctx context.Context, codes []string) ([]models.Article, error) {
	query := `
        SELECT
            B.reference_y2,
            B.designation,
            B.code_taille,
            B.code_couleur,
            B.taille,
            B.couleur,
            B.ref_fourn,
            B.code_fourn,
            B.code_marque,
            B.marque,
            COALESCE(B.code_theme, 'AUTRE'),
            COALESCE(B.theme, 'AUTRE'),
            B.codebarre,
            B.ean13_y2,
            B.pole,
            B.code_rayon,
            B.code_famille,
            B.code_sousfamille,
            B.code_catdouanie,
            B.code_paysorigine,
            B.code_composition,
            ROUND(B.poidsnet, 3),
            B.dimension,
            ROUND(B.achat_euro, 3),
            ROUND(B.vte_euro, 3),
            ROUND(B.vte_negoce, 3),
            B.date,
            B.collection,
            B.acheteur,
            B.code_acheteur,
            B.code_pole,
            I.imagename,
            P.photo_name,
            B.promo,
            B.volume,
            B.calcprart,
            B.pim,
            B.ga_comptaarticle,
            B.alerte
        FROM (
            SELECT DISTINCT A.reference_y2
            FROM articles A
            WHERE A.codebarre = ANY($1::varchar[]) OR A.ean13_y2 = ANY($1::varchar[])
        ) AS F
        JOIN articles B ON B.reference_y2 = F.reference_y2
        LEFT JOIN images I ON F.reference_y2 = I.codearticle
        LEFT JOIN photos P ON B.codebarre = P.codebarre
    `

	rows, err := database.DB.QueryContext(ctx, query, pq.Array(codes))
	if err != nil {
		return nil, fmt.Errorf("erreur lors de la recherche par codes-barres: %w", err)
	}
	defer rows.Close()

	return scannerArticles(rows)
}

// scannerArticles lit les lignes dans l'ordre des colonnes de get_articles_filtered
func scannerArticles(rows *sql.Rows) ([]models.Article, error) {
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

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("erreur lors de l'itération des lignes: %w", err)
	}

	return articles, nil
}
