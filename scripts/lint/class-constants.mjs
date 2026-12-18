import { twMerge } from "cn";

function isClassList(value) {
  if (value.includes("://") || /^[\w-]+\.[a-z]/i.test(value)) return false;
  const tokens = value.trim().split(/\s+/);
  const utilities = tokens.filter((token) => twMerge(token, token) === token);
  return (
    (tokens.length > 1 && utilities.length === tokens.length) ||
    utilities.some((token) => /[-:]/.test(token) || token.startsWith("["))
  );
}

function isConstant(node) {
  let parent = node.parent;
  while (parent) {
    switch (parent.type) {
      case "VariableDeclarator":
        return parent.init === node && parent.parent.kind === "const";
      case "Property":
        if (parent.value !== node) return false;
        break;
      case "ArrayExpression":
      case "ObjectExpression":
      case "TSAsExpression":
      case "TSSatisfiesExpression":
      case "ConditionalExpression":
        break;
      default:
        return false;
    }
    node = parent;
    parent = node.parent;
  }
  return false;
}

export default {
  meta: {
    type: "problem",
    messages: { wrap: "Wrap this class list in cn() so shadcn checks for unknown classes." },
  },
  create(context) {
    function check(node, value) {
      if (value && isConstant(node) && isClassList(value))
        context.report({ node, messageId: "wrap" });
    }
    return {
      Literal(node) {
        if (typeof node.value === "string") check(node, node.value);
      },
      TemplateLiteral(node) {
        if (!node.expressions.length) check(node, node.quasis[0].value.cooked);
      },
    };
  },
};
