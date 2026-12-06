export default {
  settings: {
    categories: {
      filters: "Filtry",
      autoReply: "Automatická odpověď"
    }
  },
  managesieve: {
    title: "Filtry",
    description: "Přidejte vlastní pravidla pro zpracování a ukládání zpráv.",
    loadError: "Filtry se nepodařilo načíst.",
    loadErrorRetry: "Zkuste to znovu",
    tabs: {
      switchToRaw: "Editor skriptu"
    },
    warningRawSwitchTitle: "Přepnout na úpravu skriptu",
    warningRawSwitchConfirm: "Přepnout",
    warningRawSwitch: "Po přepnutí na úpravu skriptu jej již nebude možné upravovat ve vizuálním editoru. Pokračovat?",
    toast: {
      saveError: "Filtry se nepodařilo uložit. Zkuste to prosím znovu.",
      validateError: "Skript nelze ověřit. Zkuste to prosím znovu.",
      saved: "Pravidla uložena a aktivována.",
      deactivated: "Pravidla deaktivována.",
      valid: "Skript je platný!",
      networkError: "Došlo k chybě sítě.",
      autoReplyOn: "Automatická odpověď je zapnutá. Než začnou filtry odesílat vlastní odpověď v nepřítomnosti, vypněte ji v části Automatická odpověď."
    },
    visual: {
      newRule: "Nové pravidlo",
      noRules: "Nejsou definována žádná pravidla.",
      saveFilters: "Uložit",
      deleteRule: "Smazat pravidlo",
      remove: "Odebrat",
      add: "Přidat",
      if: "POKUD",
      all: "VŠECHNY",
      any: "KTERÁKOLI",
      ofTheFollowing: "se shodují následující podmínky",
      then: "PAK",
      value: "Hodnota",
      ruleNumber: "Pravidlo {number}",
      conditionNumber: "Podmínka {number}",
      actionNumber: "Akce {number}",
      matchMode: "Způsob shody podmínek",
      field: "Pole",
      operator: "Srovnání",
      action: "Akce",
      folder: "Složka",
      actions: {
        fileinto: "Přesunout do složky",
        discard: "Zahodit (smazat)",
        redirect: "Přesměrovat na e-mail",
        stop: "Zastavit vyhodnocování pravidel"
      },
      fields: {
        subject: "Předmět",
        from: "Od",
        to: "Komu",
        body: "Tělo zprávy",
        size: "Velikost",
        emailAddress: "E-mailová adresa"
      },
      operators: {
        contains: "Obsahuje",
        not_contains: "Neobsahuje",
        is: "Je přesně",
        not_is: "Není přesně",
        over: "Nad",
        under: "Pod"
      }
    },
    raw: {
      validate: "Ověřit",
      save: "Uložit",
      script: "Filtrovací skript"
    },
    autoReply: {
      title: "Automatická odpověď",
      description: "Automaticky odpovídejte lidem, kteří vám píší, když jste pryč.",
      enable: "Odeslat automatickou odpověď",
      stateActive: "Automatická odpověď je nyní aktivní.",
      stateActiveUntil: "Automatická odpověď je aktivní do {date}.",
      stateScheduled: "Začátek je naplánován na {date}.",
      stateFinished: "Datum ukončení již uplynulo. Automatické odpovědi se neodesílají.",
      subject: "Předmět",
      subjectDesc: "Volitelné. Pokud ponecháte prázdné, předmět zvolí poštovní server.",
      subjectPlaceholder: "Mimo kancelář",
      message: "Zpráva",
      messageDesc: "Co dostane každý, kdo vám napíše.",
      messagePlaceholder: "Jsem pryč do 15. a odpovím, až se vrátím.",
      dates: "Termíny",
      datesDesc: "Volitelné. Prázdné datum ponechá příslušnou hranici neomezenou. Den trvá od půlnoci do půlnoci ve vašem časovém pásmu.",
      startDate: "Datum zahájení",
      endDate: "Datum ukončení",
      interval: "Znovu odpovědět stejnému odesílateli po",
      intervalDesc: "Pokud vám někdo během této doby napíše několikrát, obdrží jen jednu odpověď. Hromadná a automatická pošta odpověď nedostává.",
      days: {
        one: "{count} den",
        few: "{count} dny",
        other: "{count} dní"
      },
      save: "Uložit",
      saved: "Automatická odpověď uložena.",
      turnedOff: "Automatická odpověď vypnuta.",
      unsupported: "Tento poštovní server nenabízí automatické odpovědi.",
      ownVacation: "Vaše filtry již odesílají vlastní automatickou odpověď. Odeberte ji v editoru skriptu v části Filtry a nastavte ji zde.",
      errors: {
        emptyMessage: "Napište zprávu, kterou odesílatelé obdrží, nebo vypněte automatickou odpověď.",
        invalidWindow: "Datum zahájení nemůže být pozdější než datum ukončení.",
        loadError: "Nepodařilo se načíst automatickou odpověď.",
        saveError: "Automatickou odpověď nelze uložit."
      }
    }
  }
};
