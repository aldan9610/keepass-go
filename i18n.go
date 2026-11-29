package main

import "strings"

// I18n is a tiny key-value translator for the UI languages we ship (en, es).
type I18n struct {
	lang  string
	table map[string]string
}

func NewI18n(lang string) *I18n {
	i := &I18n{lang: lang, table: translations[lang]}
	if i.table == nil {
		i.lang = "en"
		i.table = translations["en"]
	}
	return i
}

// T returns the translation for key, falling back to English then the key.
func (i *I18n) T(key string) string {
	if v, ok := i.table[key]; ok {
		return v
	}
	if v, ok := translations["en"][key]; ok {
		return v
	}
	return key
}

// Lang returns the active language code.
func (i *I18n) Lang() string { return i.lang }

var translations = map[string]map[string]string{
	"en": en,
	"es": es,
}

var en = map[string]string{
	// generic
	"ok":                 "OK",
	"cancel":             "Cancel",
	"close":              "Close",
	"save":               "Save",
	"yes":                "Yes",
	"no":                 "No",
	"error":              "Error",
	"warning":            "Warning",
	"retry":              "Retry",
	"unknownDatabase":    "No open database.",
	"wrongCredentialsOrFile": "Invalid credentials or corrupted file.",

	// welcome screen
	"welcomeTitle":   "Welcome to keepass-go",
	"welcomeText":    "Create a new database or open an existing one to get started.",
	"createDatabase": "Create Database",
	"openDatabase":   "Open Database",
	"importFile":     "Import File",

	// toolbar / menus
	"toolbarSave":          "Save database",
	"toolbarNewEntry":      "Create a new entry",
	"toolbarNewGroup":      "Create a new group",
	"toolbarCopyUser":      "Copy username",
	"toolbarCopyPassword":  "Copy password",
	"toolbarCopyURL":       "Copy URL",
	"toolbarAutoType":      "Perform Auto-Type",
	"browserIntegration":   "Browser Integration",
	"databaseSettings":     "Database settings",
	"appSettings":          "Application settings",
	"passwordGenerator":    "Password Generator",
	"lockDatabases":        "Lock databases",
	"about":                "About",
	"menuFile":             "File",
	"menuEntries":          "Entries",
	"menuGroups":           "Groups",
	"menuTools":            "Tools",
	"menuView":             "View",
	"menuHelp":             "Help",
	"menuNewDatabase":      "New Database…",
	"menuOpenDatabase":     "Open Database…",
	"menuSaveDatabase":     "Save Database",
	"menuSaveAsDatabase":   "Save Database As…",
	"menuCloseDatabase":    "Close Database",
	"menuDatabaseSettings": "Database Settings…",
	"menuChangeMasterKey":  "Change Master Key…",
	"menuQuit":             "Quit",
	"menuNewEntry":         "New Entry…",
	"menuEditEntry":        "Edit Entry…",
	"menuDeleteEntry":      "Delete Entry",
	"menuDuplicateEntry":   "Duplicate Entry",
	"menuCopyUsername":     "Copy Username",
	"menuCopyPassword":     "Copy Password",
	"menuCopyURL":          "Copy URL",
	"menuCopyNotes":        "Copy Notes",
	"menuAutoType":         "Perform Auto-Type",
	"menuTOTP":             "Show TOTP…",
	"menuSetupTOTP":        "Set up TOTP…",
	"menuNewGroup":         "New Group…",
	"menuEditGroup":        "Edit Group…",
	"menuDeleteGroup":      "Delete Group",
	"menuSortGroupsAZ":     "Sort Groups A-Z",
	"menuSortGroupsZA":     "Sort Groups Z-A",
	"menuEmptyRecycleBin":  "Empty Recycle Bin",
	"menuMoveToGroup":      "Move to group…",
	"menuSettings":         "Settings…",
	"menuPasswordGen":      "Password Generator…",
	"menuAbout":            "About keepass-go",

	// entry view
	"colGroup":     "Group",
	"colTitle":     "Title",
	"colUsername":  "Username",
	"colPassword":  "Password",
	"colURL":       "URL",
	"colNotes":     "Notes",
	"colExpires":   "Expires",
	"colModified":  "Modified",
	"colCreated":   "Created",
	"colAccessed":  "Accessed",
	"colAttachments": "Attachments",
	"colTags":      "Tags",
	"entrySearchPlaceholder": "Search…",

	// preview panel
	"previewNoSelection": "No entry selected",
	"previewUsername":    "Username",
	"previewPassword":    "Password",
	"previewURL":         "URL",
	"previewNotes":       "Notes",
	"previewTOTP":        "TOTP",
	"previewTags":        "Tags",
	"previewAttachments": "Attachments",
	"previewExpires":     "Expires",
	"previewWeak":        "Weak password",

	// dialogs: entry editor
	"entryTitle":        "Entry",
	"tabGeneral":        "General",
	"tabAdvanced":       "Advanced",
	"tabIcon":           "Icon",
	"tabAutoType":       "Auto-Type",
	"tabBrowser":        "Browser Integration",
	"tabHistory":        "History",
	"fTitle":            "Title",
	"fUsername":         "Username",
	"fPassword":         "Password",
	"fURL":              "URL",
	"fNotes":            "Notes",
	"fTags":             "Tags",
	"fExpires":          "Expires",
	"fExpiryTime":       "Expiry time",
	"fIcon":             "Icon",
	"fCustomAttr":       "Custom Attributes",
	"fAttrKey":          "Name",
	"fAttrValue":        "Value",
	"fAttrProtected":    "Protect",
	"fAttachments":      "Attachments",
	"fAddAttachment":    "Add attachment",
	"fSaveAttachment":   "Save to file…",
	"fRemoveAttachment": "Remove",
	"fAutoTypeEnabled":  "Enable Auto-Type",
	"fDefaultSequence":  "Default sequence",
	"fAssocWindow":      "Window",
	"fAssocSequence":    "Sequence",
	"strengthBad":       "Bad",
	"strengthPoor":      "Poor",
	"strengthWeak":      "Weak",
	"strengthGood":      "Good",
	"strengthExcellent": "Excellent",

	// dialogs: group editor
	"groupTitle":       "Group",
	"fGroupName":       "Name",
	"fGroupNotes":      "Notes",
	"fAutoTypeSetting": "Auto-Type",
	"fSearchSetting":   "Search",
	"inherit":          "Inherit from parent",
	"enable":           "Enable",
	"disable":          "Disable",

	// dialogs: database wizard
	"wizardTitle":        "New Database",
	"wizardTabGeneral":   "General",
	"wizardTabSecurity":  "Encryption",
	"wizardTabMetadata":  "Metadata",
	"wizardName":         "Database name",
	"wizardDescription":  "Description",
	"wizardPassword":     "Master password",
	"wizardPassword2":    "Confirm password",
	"wizardKeyFile":      "Key file",
	"wizardKeyFileBrowse": "Browse…",
	"wizardNoKeyFile":    "No key file",
	"wizardVersion":      "File version",
	"wizardKdf":          "Key derivation",
	"wizardRounds":       "Rounds",
	"wizardDecryption":   "Decryption time: 600 ms",
	"wizardPasswordMismatch": "Passwords do not match.",
	"wizardPasswordEmpty":    "Please enter a master password or select a key file.",

	// dialogs: unlock
	"unlockTitle":  "Unlock Database",
	"unlockFile":   "Database file",
	"unlockPassword": "Master password",
	"unlockKeyFile": "Key file",

	// dialogs: TOTP
	"totpTitle":    "TOTP",
	"totpSetup":    "Setup TOTP",
	"totpSecret":   "Secret (Base32)",
	"totpDigits":   "Digits",
	"totpPeriod":   "Period (s)",
	"totpAlgorithm": "Algorithm",
	"totpSteam":    "Steam encoder",

	// dialogs: generator
	"generatorTitle":  "Password Generator",
	"genModePass":     "Password",
	"genModePhrase":   "Passphrase",
	"genLength":       "Length",
	"genWordCount":    "Word count",
	"genSeparator":    "Separator",
	"genWordCase":     "Word case",
	"genUpper":        "Upper-case (A-Z)",
	"genLower":        "Lower-case (a-z)",
	"genNumbers":      "Numbers (0-9)",
	"genBraces":       "Braces ({[()]}",
	"genPunctuation":  "Punctuation (,;:.)",
	"genQuotes":       "Quotes ('`\"",
	"genDashes":       "Dashes (-_)",
	"genMath":         "Math (+=<>*^%)",
	"genLogograms":    "Logograms (#$%&@!?)",
	"genExtended":     "Extended ASCII (§«©…)",
	"genExcludeChars": "Exclude characters",
	"genExtraChars":   "Additional characters",
	"genLookAlike":    "Exclude look-alike characters",
	"genEveryGroup":   "Pick characters from every group",
	"genHex":          "Hexadecimal only (0-9, A-F)",
	"genCaseLower":    "lower",
	"genCaseUpper":    "UPPER",
	"genCaseTitle":    "Title",
	"genCopy":         "Copy",
	"genUse":          "Use Password",

	// search
	"searchResults":     "Search results",
	"searchHint":        "Search terms: user: tag: url: is:expired has:totp -exclude +exact",
	"searchesAndTags":   "Searches and Tags",
	"searchAllEntries":  "All entries",

	// recycle bin
	"recycleBin": "Recycle Bin",
	"emptyRecycleBinTitle":   "Empty recycle bin?",
	"emptyRecycleBinMessage": "All entries and groups inside the recycle bin will be permanently deleted.",
	"confirmDeleteEntry":     "Do you really want to delete this entry?",
	"confirmDeleteGroup":     "Do you really want to delete this group and all its contents?",

	// security warnings
	"weakPasswordTitle":  "Weak password detected",
	"oldEntryTitle":      "Old password detected",
	"expiredEntryTitle":  "Expired entry",

	// settings dialog
	"settingsTitle":       "Settings",
	"setTabGeneral":       "General",
	"setTabSecurity":      "Security",
	"setTabInterface":     "Interface",
	"setLanguage":         "Language",
	"setHidePasswords":    "Hide passwords by default",
	"setClipClear":        "Clear clipboard after (seconds, 0 = never)",
	"setLockOnIdle":       "Lock databases when session is idle",
	"setLockIdle":         "Idle timeout (seconds)",
	"setAutoSave":         "Automatically save after every change",
	"setShowGroupPanel":   "Show group panel",
	"setShowPreviewPanel": "Show preview panel",
	"setTheme":            "Theme",
	"setThemeAuto":        "System default",
	"setThemeLight":       "Light",
	"setThemeDark":        "Dark",
	"setConfirmDelete":    "Confirm before moving items to the recycle bin",

	// misc
	"unsavedChangesTitle":   "Unsaved changes",
	"unsavedChangesMessage": "The database has unsaved changes. Save before closing?",
	"dragDropHint":          "Drag entries or groups here to move them",
	"attachmentsCount":      "Attachments",
	"copyOk":                "Copied to clipboard",
	"lockNow":               "Locked",
	"databasesLocked":       "Databases locked — master keys wiped from memory",

	// database settings dialog
	"dbSettingsTitle":       "Database Settings",
	"dbRecycleBin":          "Recycle bin",
	"dbRecycleBinEnabled":   "Enable recycle bin (move deleted items to a 'Recycle Bin' group)",
	"dbHistoryMaxItems":     "History: max items per entry",
	"dbHistoryMaxSize":      "History: max total size (bytes)",

	// KDF calibration
	"kdfAlgorithm":       "Algorithm",
	"kdfIterations":      "Iterations",
	"kdfRounds":          "Rounds",
	"kdfMemory":          "Memory",
	"kdfParallelism":     "Parallelism",
	"kdfTransformTime":   "Transform time",
	"kdfCalibrate":       "Benchmark",
	"kdfCalibrating":     "Benchmarking this machine…",
	"kdfCalibrated":      "Calibrated",
	"kdfCalibrateHint":   "Higher transform times slow down brute-force attacks but make unlocking slower. 600 ms is a good desktop default.",
	"kdfUnavailable":     "KDF parameters are unavailable for this database version.",

	// custom icons
	"fUploadIcon":     "Add custom icon…",
	"fUploadIconHint": "PNG / JPG, max 512 KiB",
	"fUploadIconOk":   "Custom icon added",

	// entry history
	"fHistoryRestore":  "Restore",
	"fHistoryDelete":   "Delete",
	"fHistoryRestored": "Entry restored from history",

	// settings dialog additions
	"setAutoSaveOnLock":    "Automatically save on lock",
	"setRememberLastFile":  "Reopen last database on start",
}

var es = map[string]string{
	// genéricos
	"ok":                 "Aceptar",
	"cancel":             "Cancelar",
	"close":              "Cerrar",
	"save":               "Guardar",
	"yes":                "Sí",
	"no":                 "No",
	"error":              "Error",
	"warning":            "Aviso",
	"retry":              "Reintentar",
	"unknownDatabase":    "No hay ninguna base de datos abierta.",
	"wrongCredentialsOrFile": "Credenciales inválidas o archivo dañado.",

	// pantalla de bienvenida
	"welcomeTitle":   "Bienvenido a keepass-go",
	"welcomeText":    "Crea una nueva base de datos o abre una existente para empezar.",
	"createDatabase": "Crear base de datos",
	"openDatabase":   "Abrir base de datos",
	"importFile":     "Importar archivo",

	// barra de herramientas / menús
	"toolbarSave":          "Guardar base de datos",
	"toolbarNewEntry":      "Crear una nueva entrada",
	"toolbarNewGroup":      "Crear un nuevo grupo",
	"toolbarCopyUser":      "Copiar usuario",
	"toolbarCopyPassword":  "Copiar contraseña",
	"toolbarCopyURL":       "Copiar URL",
	"toolbarAutoType":      "Ejecutar Auto-Type",
	"browserIntegration":   "Integración con navegador",
	"databaseSettings":     "Ajustes de la base de datos",
	"appSettings":          "Ajustes de la aplicación",
	"passwordGenerator":    "Generador de contraseñas",
	"lockDatabases":        "Bloquear bases de datos",
	"about":                "Acerca de",
	"menuFile":             "Archivo",
	"menuEntries":          "Entradas",
	"menuGroups":           "Grupos",
	"menuTools":            "Herramientas",
	"menuView":             "Ver",
	"menuHelp":             "Ayuda",
	"menuNewDatabase":      "Nueva base de datos…",
	"menuOpenDatabase":     "Abrir base de datos…",
	"menuSaveDatabase":     "Guardar base de datos",
	"menuSaveAsDatabase":   "Guardar base de datos como…",
	"menuCloseDatabase":    "Cerrar base de datos",
	"menuDatabaseSettings": "Ajustes de la base de datos…",
	"menuChangeMasterKey":  "Cambiar clave maestra…",
	"menuQuit":             "Salir",
	"menuNewEntry":         "Nueva entrada…",
	"menuEditEntry":        "Editar entrada…",
	"menuDeleteEntry":      "Eliminar entrada",
	"menuDuplicateEntry":   "Duplicar entrada",
	"menuCopyUsername":     "Copiar usuario",
	"menuCopyPassword":     "Copiar contraseña",
	"menuCopyURL":          "Copiar URL",
	"menuCopyNotes":        "Copiar notas",
	"menuAutoType":         "Ejecutar Auto-Type",
	"menuTOTP":             "Mostrar TOTP…",
	"menuSetupTOTP":        "Configurar TOTP…",
	"menuNewGroup":         "Nuevo grupo…",
	"menuEditGroup":        "Editar grupo…",
	"menuDeleteGroup":      "Eliminar grupo",
	"menuSortGroupsAZ":     "Ordenar grupos A-Z",
	"menuSortGroupsZA":     "Ordenar grupos Z-A",
	"menuEmptyRecycleBin":  "Vaciar papelera",
	"menuMoveToGroup":      "Mover a grupo…",
	"menuSettings":         "Ajustes…",
	"menuPasswordGen":      "Generador de contraseñas…",
	"menuAbout":            "Acerca de keepass-go",

	// vista de entradas
	"colGroup":     "Grupo",
	"colTitle":     "Título",
	"colUsername":  "Usuario",
	"colPassword":  "Contraseña",
	"colURL":       "URL",
	"colNotes":     "Notas",
	"colExpires":   "Caduca",
	"colModified":  "Modificada",
	"colCreated":   "Creada",
	"colAccessed":  "Accedida",
	"colAttachments": "Adjuntos",
	"colTags":      "Etiquetas",
	"entrySearchPlaceholder": "Buscar…",

	// panel de vista previa
	"previewNoSelection": "Ninguna entrada seleccionada",
	"previewUsername":    "Usuario",
	"previewPassword":    "Contraseña",
	"previewURL":         "URL",
	"previewNotes":       "Notas",
	"previewTOTP":        "TOTP",
	"previewTags":        "Etiquetas",
	"previewAttachments": "Adjuntos",
	"previewExpires":     "Caduca",
	"previewWeak":        "Contraseña débil",

	// diálogos: editor de entradas
	"entryTitle":        "Entrada",
	"tabGeneral":        "General",
	"tabAdvanced":       "Avanzado",
	"tabIcon":           "Icono",
	"tabAutoType":       "Auto-Type",
	"tabBrowser":        "Integración con navegador",
	"tabHistory":        "Historial",
	"fTitle":            "Título",
	"fUsername":         "Usuario",
	"fPassword":         "Contraseña",
	"fURL":              "URL",
	"fNotes":            "Notas",
	"fTags":             "Etiquetas",
	"fExpires":          "Caduca",
	"fExpiryTime":       "Fecha de caducidad",
	"fIcon":             "Icono",
	"fCustomAttr":       "Atributos personalizados",
	"fAttrKey":          "Nombre",
	"fAttrValue":        "Valor",
	"fAttrProtected":    "Proteger",
	"fAttachments":      "Adjuntos",
	"fAddAttachment":    "Añadir adjunto",
	"fSaveAttachment":   "Guardar en archivo…",
	"fRemoveAttachment": "Eliminar",
	"fAutoTypeEnabled":  "Activar Auto-Type",
	"fDefaultSequence":  "Secuencia por defecto",
	"fAssocWindow":      "Ventana",
	"fAssocSequence":    "Secuencia",
	"strengthBad":       "Mala",
	"strengthPoor":      "Pobre",
	"strengthWeak":      "Débil",
	"strengthGood":      "Buena",
	"strengthExcellent": "Excelente",

	// diálogos: editor de grupos
	"groupTitle":       "Grupo",
	"fGroupName":       "Nombre",
	"fGroupNotes":      "Notas",
	"fAutoTypeSetting": "Auto-Type",
	"fSearchSetting":   "Búsqueda",
	"inherit":          "Heredar del padre",
	"enable":           "Activar",
	"disable":          "Desactivar",

	// diálogos: asistente de nueva base de datos
	"wizardTitle":        "Nueva base de datos",
	"wizardTabGeneral":   "General",
	"wizardTabSecurity":  "Cifrado",
	"wizardTabMetadata":  "Metadatos",
	"wizardName":         "Nombre de la base de datos",
	"wizardDescription":  "Descripción",
	"wizardPassword":     "Contraseña maestra",
	"wizardPassword2":    "Confirmar contraseña",
	"wizardKeyFile":      "Archivo de clave",
	"wizardKeyFileBrowse": "Examinar…",
	"wizardNoKeyFile":    "Sin archivo de clave",
	"wizardVersion":      "Versión del archivo",
	"wizardKdf":          "Derivación de clave",
	"wizardRounds":       "Iteraciones",
	"wizardDecryption":   "Tiempo de descifrado: 600 ms",
	"wizardPasswordMismatch": "Las contraseñas no coinciden.",
	"wizardPasswordEmpty":    "Introduce una contraseña maestra o selecciona un archivo de clave.",

	// diálogos: desbloqueo
	"unlockTitle":    "Desbloquear base de datos",
	"unlockFile":     "Archivo de base de datos",
	"unlockPassword": "Contraseña maestra",
	"unlockKeyFile":  "Archivo de clave",

	// diálogos: TOTP
	"totpTitle":     "TOTP",
	"totpSetup":     "Configurar TOTP",
	"totpSecret":    "Secreto (Base32)",
	"totpDigits":    "Dígitos",
	"totpPeriod":    "Periodo (s)",
	"totpAlgorithm": "Algoritmo",
	"totpSteam":     "Codificador Steam",

	// diálogos: generador
	"generatorTitle": "Generador de contraseñas",
	"genModePass":    "Contraseña",
	"genModePhrase":  "Frase de contraseña",
	"genLength":      "Longitud",
	"genWordCount":   "Número de palabras",
	"genSeparator":   "Separador",
	"genWordCase":    "Capitalización",
	"genUpper":       "Mayúsculas (A-Z)",
	"genLower":       "Minúsculas (a-z)",
	"genNumbers":     "Números (0-9)",
	"genBraces":      "Llaves ({[()]}",
	"genPunctuation": "Puntuación (,;:.)",
	"genQuotes":      "Comillas ('`\"",
	"genDashes":      "Guiones (-_)",
	"genMath":        "Matemáticos (+=<>*^%)",
	"genLogograms":   "Logogramas (#$%&@!?)",
	"genExtended":    "ASCII extendido (§«©…)",
	"genExcludeChars": "Excluir caracteres",
	"genExtraChars":  "Caracteres adicionales",
	"genLookAlike":   "Excluir caracteres similares",
	"genEveryGroup":  "Tomar caracteres de cada grupo",
	"genHex":         "Solo hexadecimal (0-9, A-F)",
	"genCaseLower":   "minúsculas",
	"genCaseUpper":   "MAYÚSCULAS",
	"genCaseTitle":   "Capitalizado",
	"genCopy":        "Copiar",
	"genUse":         "Usar contraseña",

	// búsqueda
	"searchResults":     "Resultados de búsqueda",
	"searchHint":        "Términos: user: tag: url: is:expired has:totp -excluir +exacto",
	"searchesAndTags":   "Búsquedas y etiquetas",
	"searchAllEntries":  "Todas las entradas",

	// papelera
	"recycleBin": "Papelera de reciclaje",
	"emptyRecycleBinTitle":   "¿Vaciar la papelera?",
	"emptyRecycleBinMessage": "Todas las entradas y grupos de la papelera se eliminarán definitivamente.",
	"confirmDeleteEntry":     "¿Seguro que quieres eliminar esta entrada?",
	"confirmDeleteGroup":     "¿Seguro que quieres eliminar este grupo y todo su contenido?",

	// avisos de seguridad
	"weakPasswordTitle":  "Contraseña débil detectada",
	"oldEntryTitle":      "Contraseña antigua detectada",
	"expiredEntryTitle":  "Entrada caducada",

	// diálogo de ajustes
	"settingsTitle":       "Ajustes",
	"setTabGeneral":       "General",
	"setTabSecurity":      "Seguridad",
	"setTabInterface":     "Interfaz",
	"setLanguage":         "Idioma",
	"setHidePasswords":    "Ocultar contraseñas por defecto",
	"setClipClear":        "Vaciar portapapeles tras (segundos, 0 = nunca)",
	"setLockOnIdle":       "Bloquear bases de datos al estar inactivo",
	"setLockIdle":         "Tiempo de inactividad (segundos)",
	"setAutoSave":         "Guardar automáticamente tras cada cambio",
	"setShowGroupPanel":   "Mostrar panel de grupos",
	"setShowPreviewPanel": "Mostrar panel de vista previa",
	"setTheme":            "Tema",
	"setThemeAuto":        "Predeterminado del sistema",
	"setThemeLight":       "Claro",
	"setThemeDark":        "Oscuro",
	"setConfirmDelete":    "Confirmar antes de mover elementos a la papelera",

	// varios
	"unsavedChangesTitle":   "Cambios sin guardar",
	"unsavedChangesMessage": "La base de datos tiene cambios sin guardar. ¿Guardar antes de cerrar?",
	"dragDropHint":          "Arrastra entradas o grupos aquí para moverlos",
	"attachmentsCount":      "Adjuntos",
	"copyOk":                "Copiado al portapapeles",
	"lockNow":               "Bloqueado",
	"databasesLocked":       "Bases de datos bloqueadas: claves maestras eliminadas de memoria",

	// diálogo de ajustes de la base de datos
	"dbSettingsTitle":       "Ajustes de la base de datos",
	"dbRecycleBin":          "Papelera",
	"dbRecycleBinEnabled":   "Activar papelera (mover lo eliminado a un grupo «Papelera»)",
	"dbHistoryMaxItems":     "Historial: máximo de instantáneas por entrada",
	"dbHistoryMaxSize":      "Historial: tamaño máximo total (bytes)",

	// calibración KDF
	"kdfAlgorithm":       "Algoritmo",
	"kdfIterations":      "Iteraciones",
	"kdfRounds":          "Rondas",
	"kdfMemory":          "Memoria",
	"kdfParallelism":     "Paralelismo",
	"kdfTransformTime":   "Tiempo de transformación",
	"kdfCalibrate":       "Medir",
	"kdfCalibrating":     "Midiendo esta máquina…",
	"kdfCalibrated":      "Calibrado",
	"kdfCalibrateHint":   "Un tiempo mayor frena los ataques de fuerza bruta pero hace el desbloqueo más lento. 600 ms es un buen valor de escritorio.",
	"kdfUnavailable":     "Los parámetros KDF no están disponibles para esta versión de base de datos.",

	// iconos personalizados
	"fUploadIcon":     "Añadir icono personalizado…",
	"fUploadIconHint": "PNG / JPG, máx. 512 KiB",
	"fUploadIconOk":   "Icono personalizado añadido",

	// historial de entradas
	"fHistoryRestore":  "Restaurar",
	"fHistoryDelete":   "Eliminar",
	"fHistoryRestored": "Entrada restaurada del historial",

	// adiciones al diálogo de ajustes
	"setAutoSaveOnLock":    "Guardar automáticamente al bloquear",
	"setRememberLastFile":  "Reabrir la última base de datos al arrancar",
}

// ensure both maps stay in sync (checked at init in debug builds via tests)
func init() {
	for k := range en {
		if _, ok := es[k]; !ok {
			es[k] = en[k]
		}
	}
	for k := range es {
		if _, ok := en[k]; !ok {
			delete(es, k)
		}
	}
	_ = strings.TrimSpace
}
