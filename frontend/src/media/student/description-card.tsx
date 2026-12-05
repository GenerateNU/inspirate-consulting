import { Files } from "lucide-react";

import { Card, CardContent } from "@/components/ui/card";
import { cn } from "@/lib/utils";
import CardIconHeader from "../shared/card-icon-header";
import { panelClassName } from "../shared/media-styles";

interface DescriptionCardProps {
  description: string;
}

// read-only "Description" card under the student's video
export default function DescriptionCard({ description }: DescriptionCardProps) {
  return (
    <Card className={panelClassName}>
      <CardIconHeader icon={Files} title="Description" />
      <CardContent className="px-5">
        <p
          className={cn(
            "font-host text-sm leading-relaxed whitespace-pre-wrap",
            description ? "text-charcoal" : "text-dark-greyish-brown",
          )}
        >
          {description || "No description."}
        </p>
      </CardContent>
    </Card>
  );
}
