import classConstants from "./class-constants.mjs";

const spacing = new Set([
  "0",
  "0.5",
  "1",
  "1.5",
  "2",
  "2.5",
  "3",
  "3.5",
  "4",
  "5",
  "6",
  "7",
  "8",
  "9",
  "10",
  "12",
  "14",
  "16",
  "20",
]);

const tokens = {
  meta: {
    type: "problem",
    schema: [],
    messages: {
      spacing:
        'Use a spacing token (control, inset, panel, gutter) or the shared scale instead of "{{token}}".',
      theme: 'Use a semantic theme token instead of "{{token}}". Define both themes in theme.css.',
    },
  },
  create(context) {
    function check(node, value) {
      if (typeof value !== "string" || !value.includes("-")) return;
      for (const token of value.split(/\s+/)) {
        const size = token.match(/(?:^|:)!?(?:p[trblxyse]?|gap(?:-[xy])?)-(\d+(?:\.\d+)?)!?$/);
        if (size && !spacing.has(size[1])) {
          context.report({ node, messageId: "spacing", data: { token } });
        }
        if (
          /(?:^|:)dark:(?:[^:]+:)*!?(?:bg|text|border|divide|outline|ring|fill|stroke|shadow|accent|caret|decoration|from|via|to|placeholder)-/.test(
            token,
          )
        ) {
          context.report({ node, messageId: "theme", data: { token } });
        }
      }
    }
    return {
      Literal(node) {
        check(node, node.value);
      },
      TemplateElement(node) {
        check(node, node.value.cooked);
      },
    };
  },
};

export default { meta: { name: "design" }, rules: { tokens, "class-constants": classConstants } };
