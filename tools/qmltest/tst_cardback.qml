import QtQuick
import QtTest
import "../../shell"
import "../../shell/cards" as Cards
import "../../games/patience" as Patience

// The card backs of Settings (Prefs.cardBack). tst_cardback.ini is the settings file: cardBack=purple, a value
// that is none of the three. Both kinds of card then draw the lattice; each of the three names draws its own back.
Item {
    width: 600; height: 400
    Cards.Card { id: shellCard }
    Patience.Card { id: patienceCard; up: false; width: 120; height: 170 }

    TestCase {
        name: "CardBack"
        when: windowShown

        function lattice(card) {
            for (let i = 0; i < card.children.length; i++) {
                const k = card.children[i]
                if (k instanceof Loader && k.active && k.item && k.item.kind !== undefined) return "drawn " + k.item.kind
            }
            return "lattice"
        }

        function test_aWrongValueInTheFileShowsTheLattice() {
            compare(Prefs.cardBack, "purple", "the settings file was read")
            compare(shellCard.back, "purple")
            compare(shellCard.backKind, "lattice")
            compare(shellCard.color, Theme.backGround("lattice"))
            compare(lattice(shellCard), "lattice")
            compare(patienceCard.backKind, "lattice")
            compare(patienceCard.color, Theme.backGround("lattice"))
            compare(lattice(patienceCard), "lattice")
        }

        function test_theThreeBacks() {
            const backs = ["lattice", "stripes", "checks"]
            compare(Theme.backs.map(function (b) { return b[0] }), backs)
            for (let i = 0; i < backs.length; i++) {
                Prefs.cardBack = backs[i]
                compare(shellCard.backKind, backs[i])
                compare(patienceCard.backKind, backs[i])
                tryCompare(shellCard, "color", Theme.backGround(backs[i]))
                compare(lattice(shellCard), i === 0 ? "lattice" : "drawn " + backs[i])
                compare(lattice(patienceCard), i === 0 ? "lattice" : "drawn " + backs[i])
            }
            Prefs.cardBack = "purple"
        }

        function test_otherValuesDrawTheLattice() {
            const wrong = ["", "Stripes", "lattice ", "red", "checks2"]
            for (let i = 0; i < wrong.length; i++) compare(Theme.backKind(wrong[i]), "lattice", wrong[i])
        }
    }
}
