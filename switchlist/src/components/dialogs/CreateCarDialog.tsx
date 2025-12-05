import React, { useState } from 'react';
import {
  Button,
  Input,
  Dialog,
  Field,
  VStack,
} from '@chakra-ui/react';

interface CreateCarDialogProps {
  onCarCreated: (roadNumber: string, carType: string) => void;
}

export const CreateCarDialog: React.FC<CreateCarDialogProps> = ({ onCarCreated }) => {
  const [open, setOpen] = useState(false);
  const [roadNumber, setRoadNumber] = useState('');
  const [carType, setCarType] = useState('');
  const [isLoading, setIsLoading] = useState(false);

  const handleCreate = async () => {
    if (!roadNumber.trim() || !carType.trim()) return;
    
    setIsLoading(true);
    try {
      await onCarCreated(roadNumber, carType);
      setRoadNumber('');
      setCarType('');
      setOpen(false);
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <>
      <Button colorPalette="blue" onClick={() => setOpen(true)}>
        Create Car
      </Button>

      <Dialog.Root open={open} onOpenChange={(details) => setOpen(details.open)}>
        <Dialog.Backdrop />
        <Dialog.Positioner>
          <Dialog.Content>
            <Dialog.Header>Create New Car</Dialog.Header>
            <Dialog.CloseTrigger />
            <Dialog.Body>
              <VStack gap={4}>
                <Field.Root>
                  <Field.Label>Road Number</Field.Label>
                  <Input
                    placeholder="e.g., SP 123456"
                    value={roadNumber}
                    onChange={(e) => setRoadNumber(e.target.value)}
                  />
                </Field.Root>
                <Field.Root>
                  <Field.Label>Car Type</Field.Label>
                  <Input
                    placeholder="e.g., Boxcar"
                    value={carType}
                    onChange={(e) => setCarType(e.target.value)}
                    onKeyPress={(e) => e.key === 'Enter' && handleCreate()}
                  />
                </Field.Root>
              </VStack>
            </Dialog.Body>
            <Dialog.Footer gap={2}>
              <Button variant="outline" onClick={() => setOpen(false)}>
                Cancel
              </Button>
              <Button colorPalette="blue" loading={isLoading} onClick={handleCreate}>
                Create
              </Button>
            </Dialog.Footer>
          </Dialog.Content>
        </Dialog.Positioner>
      </Dialog.Root>
    </>
  );
};

export default CreateCarDialog;
