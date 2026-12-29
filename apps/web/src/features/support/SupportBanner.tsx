// The banner on every page of a support visit (S65, OPS-06). It says whose trust is open and that
// nothing can be changed, and gives the way back to the console.
import { Link } from "react-router";
import { Alert, Anchor, Group, Text } from "@mantine/core";
import type { Here } from "@/lib/auth";
import { consoleTrustPath } from "./support";

/** supportWords is what the banner says, so a test can assert the words without a browser. */
export const supportWords = (trust: string) => `Preopsis support: viewing ${trust}. You can look but not change anything`;

export function SupportBanner({ here }: { here: Here }) {
  return (
    <Alert color="grape" mb="md" role="status" aria-label="Preopsis support">
      <Group justify="space-between" wrap="wrap" gap="xs">
        <Text size="sm" fw={500}>{supportWords(here.trust.name)}</Text>
        <Anchor component={Link} to={consoleTrustPath(here.trust.id)} size="sm">
          Back to the console
        </Anchor>
      </Group>
    </Alert>
  );
}
