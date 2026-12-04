import { useEffect, useRef, useState } from "react";
import { useNavigate } from "react-router-dom";

import type { Media } from "../../api/models";
import { Button } from "@/components/ui/button";
import DetailsCard from "./details-card";
import ExitDialog from "./exit-dialog";
import MediaHeader from "../shared/media-header";
import MediaPageBody from "../shared/media-page-body";
import { primaryButtonClassName } from "../shared/media-styles";
import { useMediaEditForm } from "./hooks/use-media-edit-form";
import VideoCard from "./video-card";
import { ErrorMessage } from "@/components/ui/error-message";

interface MediaEditorProps {
  // null when creating a new module
  media: Media | null;
  onSaved: (saved: Media) => void;
}

// the create/edit form
export default function MediaEditor({ media, onSaved }: MediaEditorProps) {
  const navigate = useNavigate();
  const form = useMediaEditForm(media, onSaved);
  const [confirmingExit, setConfirmingExit] = useState(false);
  const errorRef = useRef<HTMLDivElement>(null);

  const exit = () => navigate(-1);
  const saveLabel = form.saving
    ? "Saving..."
    : media
      ? "Save Module"
      : "Publish Module";

  // the error shows at the top of the form, so bring it into view when the
  // bottom button was the one pressed
  useEffect(() => {
    if (form.validationError || form.error) {
      errorRef.current?.scrollIntoView({
        behavior: "smooth",
        block: "nearest",
      });
    }
  }, [form.validationError, form.error]);

  return (
    <form
      className="contents"
      onSubmit={(e) => {
        e.preventDefault();
        form.save();
      }}
    >
      <MediaHeader
        title={form.title.trim() || media?.title || "New Module"}
        onBack={() => (form.dirty ? setConfirmingExit(true) : exit())}
        action={
          <Button
            type="submit"
            disabled={form.saving}
            className={primaryButtonClassName}
          >
            {form.saving ? "Saving..." : media ? "Save" : "Publish"}
          </Button>
        }
      />

      <MediaPageBody>
        <div ref={errorRef} className="scroll-mt-6 empty:hidden">
          <ErrorMessage
            message={form.validationError}
            error={form.error}
            prefix={
              form.validationError
                ? undefined
                : media
                  ? "Couldn't save"
                  : "Couldn't publish"
            }
          />
        </div>
        <DetailsCard form={form} />
        <VideoCard form={form} />
        {/* same as the header's button, so a long form doesn't need a scroll back up */}
        <div className="flex justify-end">
          <Button
            type="submit"
            disabled={form.saving}
            className={primaryButtonClassName}
          >
            {saveLabel}
          </Button>
        </div>
      </MediaPageBody>

      <ExitDialog
        open={confirmingExit}
        onOpenChange={setConfirmingExit}
        onExit={exit}
      />
    </form>
  );
}
