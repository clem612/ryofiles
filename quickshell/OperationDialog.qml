// One small prompt for file operations: rename, destination or confirmation.
// The shape and controls come from Lithic, so the dialog follows the live style.
import QtQuick
import QtQuick.Controls as Controls
import Lithic
import Ryoku.Ui.Singletons

Dialog {
    id: dialog

    property string prompt: ""
    property string fieldLabel: ""
    property string initialText: ""
    property string confirmLabel: "Confirm"
    property bool needsText: true
    property bool busy: false

    signal confirmed(string text)

    title: dialog.prompt
    dialogWidth: 460
    closePolicy: dialog.busy ? 0 : (Controls.Popup.CloseOnEscape | Controls.Popup.CloseOnPressOutside)
    actions: [
        { text: I18n.tr("Cancel"), kind: "quiet", enabled: !dialog.busy },
        { text: dialog.confirmLabel, kind: "gold", enabled: !dialog.busy && (!dialog.needsText || field.text.length > 0), closeOnTrigger: false }
    ]
    onActionTriggered: index => {
        if (index === 1)
            dialog.submit();
    }

    function openFor(prompt, label, initial, confirm, withField) {
        dialog.prompt = prompt;
        dialog.fieldLabel = label;
        dialog.initialText = initial || "";
        dialog.confirmLabel = confirm;
        dialog.needsText = withField !== false;
        field.text = dialog.initialText;
        dialog.open();
        if (dialog.needsText)
            field.forceActiveFocus();
    }

    function submit() {
        dialog.close();
        dialog.confirmed(field.text);
    }

    Column {
        width: parent ? parent.width : 0
        spacing: LithicTokens.space.s3

        Label {
            width: parent.width
            text: dialog.fieldLabel
            typeRole: "body"
            inkRole: "fg2"
            // RF-003: confirmations have no field, so show the label when it has text.
            visible: dialog.fieldLabel.length > 0
            wrapMode: Text.Wrap
            elide: Text.ElideNone
        }

        TextField {
            id: field
            width: parent.width
            label: dialog.fieldLabel
            text: dialog.initialText
            visible: dialog.needsText
            onAccepted: dialog.submit()
        }
    }
}
