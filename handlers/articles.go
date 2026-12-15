package handlers

import (
	"api-go/models"
	"api-go/services"
	"api-go/utils"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

type ArticlesHandler struct {
	articleService *services.ArticleService
}

func NewArticlesHandler() *ArticlesHandler {
	return &ArticlesHandler{
		articleService: services.NewArticleService(),
	}
}

func (h *ArticlesHandler) GetArticlesDeep(c *gin.Context) {
	// Récupérer les paramètres
	reference := c.Query("reference")
	marques := c.Query("marques")
	themes := c.Query("themes")
	rayons := c.Query("rayons")
	familles := c.Query("familles")
	sousfamilles := c.Query("sousfamilles")
	collections := c.Query("collections")
	promo := c.Query("promo")
	alerte := c.Query("alerte") // "true" : seulement les articles avec une alerte
	typePromo := c.Query("type_promo")
	depot := c.Query("depot")
	enStock := c.Query("enStock")
	monStock := c.Query("monStock")

	// Lire les fichiers JSON
	stock, err := readJSONFile("/var/archives/myedisac/data/stock.json")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la lecture de stock.json: " + err.Error()})
		return
	}

	repart, err := readJSONFile("/var/archives/myedisac/data/repart.json")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la lecture de repart.json: " + err.Error()})
		return
	}

	prixPromo, err := readJSONFile("/var/archives/myedisac/data/prixPromo.json")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la lecture de prixPromo.json: " + err.Error()})
		return
	}

	// Récupérer les articles
	// codebarres=111,222,… : recherche exacte d'une liste de codes-barres ou EAN13 (import de fichier),
	// à la place des autres filtres de sélection. Les filtres stock (enStock, monStock) s'appliquent toujours.
	var articles []models.Article
	var codesIntrouvables []string
	codes := listeCodes(c.Query("codebarres"))
	if len(codes) > maxCodesBarres {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Trop de codes-barres (%d, maximum %d)", len(codes), maxCodesBarres)})
		return
	}
	if len(codes) > 0 {
		articles, err = h.articleService.GetArticlesParCodes(c.Request.Context(), codes)
		if err == nil {
			codesIntrouvables = codesAbsents(codes, articles)
		}
	} else {
		articles, err = h.articleService.GetArticles(
			c.Request.Context(),
			reference, marques, themes, rayons, familles, sousfamilles, collections, promo, alerte,
		)
	}
	if err != nil {
		fmt.Printf("❌ Erreur dans la récupération des articles: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la récupération des articles"})
		return
	}

	if len(articles) == 0 {
		c.JSON(http.StatusOK, models.ArticlesResponse{
			Articles:          make(map[string]map[string]map[string]map[string]models.ArticleData),
			ColorsToAdd:       []models.ColorMetadata{},
			TaillesToAdd:      []models.TailleMetadata{},
			CouleursTab:       []string{},
			Ean13Tab:          []models.EAN13Metadata{},
			CodesIntrouvables: codesIntrouvables,
		})
		return
	}

	// Traiter les articles
	result := h.processArticles(articles, stock, repart, prixPromo, enStock, monStock, depot, promo, typePromo)
	result.CodesIntrouvables = codesIntrouvables

	c.JSON(http.StatusOK, result)
	fmt.Println("✅ Articles envoyés avec succès")
}

func (h *ArticlesHandler) processArticles(
	articles []models.Article,
	stock, repart, prixPromo map[string]interface{},
	enStock, monStock, depot, promo, typePromo string,
) models.ArticlesResponse {

	result := models.ArticlesResponse{
		Articles:          make(map[string]map[string]map[string]map[string]models.ArticleData),
		ColorsToAdd:       []models.ColorMetadata{},
		TaillesToAdd:      []models.TailleMetadata{},
		CouleursTab:       []string{},
		Ean13Tab:          []models.EAN13Metadata{},
		TotalArticles:     0,
		TotalCodeArticles: 0,
	}

	colorsSet := make(map[string]bool)
	taillesSet := make(map[string]bool)
	ean13Set := make(map[string]bool)
	totalArticles := 0 // Compteur local
	uniqueCodeArticle := make(map[string]bool)

	for _, article := range articles {
		// Convertir les sql.NullString en string
		codebarre := nullStringToString(article.Codebarre)
		codeArticle := nullStringToString(article.ReferenceY2)
		// Vérifier le stock
		if enStock == "true" {
			stockValue := utils.GetSumStock(stock[codebarre], monStock, depot)
			if stockValue <= 0 {
				continue
			}
		}

		// Promo et type de promo : plus de contrôle avec prixPromo.json.
		// promo=true renvoie tous les articles promo=true de la base (filtre SQL) ;
		// le front garde ceux réellement en promo (et du bon type) d'après les prix Cegid du jour.

		// Ajouter l'article
		h.addArticleToStructure(&result, article, stock, repart, prixPromo)
		h.addToMetadata(&result, article, colorsSet, taillesSet, ean13Set)
		totalArticles++ // Incrémenter le compteur
		if !uniqueCodeArticle[codeArticle] {
			uniqueCodeArticle[codeArticle] = true
		}
	}

	// Filtrer couleursTab
	var couleursTab []string
	for _, color := range result.ColorsToAdd {
		if color.CodeCouleur != "" && isValidCodeCouleur(color.CodeCouleur) {
			couleursTab = append(couleursTab, color.CodeCouleur)
		}
	}
	result.CouleursTab = couleursTab
	result.TotalArticles = totalArticles // Assigner le total
	result.TotalCodeArticles = len(uniqueCodeArticle)

	return result
}

func (h *ArticlesHandler) addArticleToStructure(
	result *models.ArticlesResponse,
	article models.Article,
	stock, repart, prixPromo map[string]interface{},
) {
	// Convertir les sql.NullString en string
	codeMarque := nullStringToString(article.CodeMarque)
	codeTheme := nullStringToString(article.CodeTheme)
	referenceY2 := nullStringToString(article.ReferenceY2)
	codebarre := nullStringToString(article.Codebarre)

	// Créer l'article data
	articleData := models.ArticleData{
		ReferenceY2:      nullStringToString(article.ReferenceY2),
		Designation:      nullStringToString(article.Designation),
		CodeTaille:       nullStringToString(article.CodeTaille),
		CodeCouleur:      nullStringToString(article.CodeCouleur),
		Taille:           nullStringToString(article.Taille),
		Couleur:          nullStringToString(article.Couleur),
		RefFourn:         nullStringToString(article.RefFourn),
		CodeFourn:        nullStringToString(article.CodeFourn),
		CodeMarque:       codeMarque,
		Marque:           nullStringToString(article.Marque),
		CodeTheme:        codeTheme,
		Theme:            nullStringToString(article.Theme),
		Codebarre:        codebarre,
		Ean13Y2:          nullStringToString(article.Ean13Y2),
		Pole:             nullStringToString(article.Pole),
		CodeRayon:        nullStringToString(article.CodeRayon),
		CodeFamille:      nullStringToString(article.CodeFamille),
		CodeSousfamille:  nullStringToString(article.CodeSousfamille),
		CodeCatdouanie:   nullStringToString(article.CodeCatdouanie),
		CodePaysorigine:  nullStringToString(article.CodePaysorigine),
		CodeComposition:  nullStringToString(article.CodeComposition),
		Poidsnet:         nullStringToString(article.Poidsnet),
		Dimension:        getDimensionValue(article.Dimension),
		AchatEuro:        nullStringToString(article.AchatEuro),
		VteEuro:          nullStringToString(article.VteEuro),
		VteNegoce:        nullStringToString(article.VteNegoce),
		Date:             nullStringToString(article.Date),
		Collection:       nullStringToString(article.Collection),
		Acheteur:         nullStringToString(article.Acheteur),
		Code_acheteur:    nullStringToString(article.Code_acheteur),
		CodePole:         nullStringToString(article.CodePole),
		Imagename:        nullStringToString(article.Imagename),
		PhotoName:        nullStringToString(article.PhotoName),
		Promo:            nullBoolToString(article.Promo),
		Volume:           getVolumeValue(article.Volume),
		Calcprart:        nullStringToString(article.Calcprart),
		Pim:              nullBoolToString(article.Pim),
		Ga_comptaarticle: nullStringToString(article.Ga_comptaarticle),
		Alerte:           nullStringToString(article.Alerte),
		Stock:            convertToMapString(stock[codebarre]),
		Repart:           convertToMapString(repart[codebarre]),
		PrixPromo:        getPromoValue(prixPromo[codebarre]),
		TypePromo:        getPromoCode(prixPromo[codebarre]),
	}

	// Initialiser les maps si nécessaire
	if result.Articles[codeMarque] == nil {
		result.Articles[codeMarque] = make(map[string]map[string]map[string]models.ArticleData)
	}
	if result.Articles[codeMarque][codeTheme] == nil {
		result.Articles[codeMarque][codeTheme] = make(map[string]map[string]models.ArticleData)
	}
	if result.Articles[codeMarque][codeTheme][referenceY2] == nil {
		result.Articles[codeMarque][codeTheme][referenceY2] = make(map[string]models.ArticleData)
	}

	result.Articles[codeMarque][codeTheme][referenceY2][codebarre] = articleData
}

func (h *ArticlesHandler) addToMetadata(
	result *models.ArticlesResponse,
	article models.Article,
	colorsSet, taillesSet, ean13Set map[string]bool,
) {
	codeCouleur := nullStringToString(article.CodeCouleur)
	couleur := nullStringToString(article.Couleur)
	codeTheme := nullStringToString(article.CodeTheme)
	referenceY2 := nullStringToString(article.ReferenceY2)
	codebarre := nullStringToString(article.Codebarre)
	codeTaille := nullStringToString(article.CodeTaille)
	taille := nullStringToString(article.Taille)
	ean13Y2 := nullStringToString(article.Ean13Y2)

	// Ajouter couleur
	if couleur != "" && codeCouleur != "" {
		if !colorsSet[codeCouleur] {
			colorsSet[codeCouleur] = true
			result.ColorsToAdd = append(result.ColorsToAdd, models.ColorMetadata{
				CodeCouleur: codeCouleur,
				Couleur:     couleur,
				CodeTheme:   codeTheme,
				ReferenceY2: referenceY2,
				Codebarre:   codebarre,
			})
		}
	}

	// Ajouter taille
	if codeTaille != "" && taille != "" {
		if !taillesSet[codeTaille] {
			taillesSet[codeTaille] = true
			result.TaillesToAdd = append(result.TaillesToAdd, models.TailleMetadata{
				CodeTaille:  codeTaille,
				Taille:      taille,
				CodeTheme:   codeTheme,
				ReferenceY2: referenceY2,
				Codebarre:   codebarre,
			})
		}
	}

	// Ajouter EAN13
	if ean13Y2 != "" {
		if !ean13Set[ean13Y2] {
			ean13Set[ean13Y2] = true
			result.Ean13Tab = append(result.Ean13Tab, models.EAN13Metadata{
				CodeTaille:  codeTaille,
				Taille:      taille,
				CodeTheme:   codeTheme,
				ReferenceY2: referenceY2,
				CodeCouleur: codeCouleur,
				Couleur:     couleur,
				Codebarre:   codebarre,
				Ean13Y2:     ean13Y2,
			})
		}
	}
}

// Fonctions utilitaires
func nullStringToString(ns sql.NullString) string {
	if ns.Valid {
		return ns.String
	}
	return ""
}

func getDimensionValue(dim sql.NullString) interface{} {
	if dim.Valid {
		return dim.String
	}
	return nil
}
func nullBoolToString(nb sql.NullBool) string {
	if nb.Valid {
		if nb.Bool {
			return "true"
		}
		return "false"
	}
	return ""
}

func getVolumeValue(vol sql.NullString) interface{} {
	if vol.Valid {
		return vol.String
	}
	return nil
}

func readJSONFile(filename string) (map[string]interface{}, error) {
	dataPath := os.Getenv("DATA_PATH")
	if dataPath == "" {
		dataPath = ""
	}

	filePath := filepath.Join(dataPath, filename)
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	return result, nil
}

func convertToMapString(value interface{}) map[string]string {
	if value == nil {
		return make(map[string]string)
	}

	if m, ok := value.(map[string]string); ok {
		return m
	}

	if m, ok := value.(map[string]interface{}); ok {
		result := make(map[string]string)
		for k, v := range m {
			if vStr, ok := v.(string); ok {
				result[k] = vStr
			} else if vFloat, ok := v.(float64); ok {
				if vFloat == float64(int(vFloat)) {
					result[k] = fmt.Sprintf("%.0f", vFloat)
				} else {
					result[k] = fmt.Sprintf("%.4f", vFloat)
				}
			} else if vInt, ok := v.(int); ok {
				result[k] = fmt.Sprintf("%d", vInt)
			} else {
				result[k] = fmt.Sprintf("%v", v)
			}
		}
		return result
	}

	return make(map[string]string)
}

func hasPromo(value interface{}) bool {
	if value == nil {
		return false
	}
	if m, ok := value.(map[string]interface{}); ok {
		_, ok := m["code"]
		return ok
	}
	return false
}

func getPromoCode(value interface{}) string {
	if value == nil {
		return ""
	}
	if m, ok := value.(map[string]interface{}); ok {
		if code, ok := m["code"].(string); ok {
			return code
		}
	}
	return ""
}

func getPromoValue(value interface{}) string {
	if value == nil {
		return ""
	}
	if m, ok := value.(map[string]interface{}); ok {
		if promo, ok := m["promo"].(string); ok {
			return promo
		}
		if promo, ok := m["promo"].(float64); ok {
			if promo == float64(int(promo)) {
				return fmt.Sprintf("%.0f", promo)
			}
			return fmt.Sprintf("%.4f", promo)
		}
	}
	return ""
}

func containsTypePromo(typePromo, promoCode string) bool {
	if typePromo == "" || promoCode == "" {
		return false
	}
	types := strings.Split(typePromo, ",")
	for _, t := range types {
		if strings.TrimSpace(t) == promoCode {
			return true
		}
	}
	return false
}

func isValidCodeCouleur(code string) bool {
	if len(code) != 6 {
		return false
	}
	for i := 0; i < 3; i++ {
		if !((code[i] >= 'A' && code[i] <= 'Z') || (code[i] >= 'a' && code[i] <= 'z') || (code[i] >= '0' && code[i] <= '9')) {
			return false
		}
	}
	for i := 3; i < 6; i++ {
		if code[i] < '0' || code[i] > '9' {
			return false
		}
	}
	return true
}

// Nombre maximum de codes-barres par appel (paramètre codebarres, dans l'URL : le front envoie des lots de 300)
const maxCodesBarres = 500

// listeCodes : "111, 222,,111" -> ["111", "222"] (espaces retirés, vides et doublons ignorés)
func listeCodes(valeur string) []string {
	var codes []string
	vus := make(map[string]bool)
	for _, code := range strings.Split(valeur, ",") {
		code = strings.TrimSpace(code)
		if code == "" || vus[code] {
			continue
		}
		vus[code] = true
		codes = append(codes, code)
	}
	return codes
}

// codesAbsents : codes demandés qui ne sont ni un code-barres ni un EAN13 des articles trouvés
func codesAbsents(codes []string, articles []models.Article) []string {
	trouves := make(map[string]bool)
	for _, a := range articles {
		trouves[nullStringToString(a.Codebarre)] = true
		trouves[nullStringToString(a.Ean13Y2)] = true
	}
	absents := []string{}
	for _, code := range codes {
		if !trouves[code] {
			absents = append(absents, code)
		}
	}
	return absents
}
