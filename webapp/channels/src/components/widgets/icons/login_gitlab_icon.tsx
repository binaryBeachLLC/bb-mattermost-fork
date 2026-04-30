// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.
//
// binarybeachio: replaced GitLab logo with bb-logo. Component name + i18n key
// kept (login_gitlab_icon, generic_icons.login.gitlab) so upstream's button
// rendering and tests still match. The button text/color come from
// GitLabSettings.ButtonText/ButtonColor (env-driven).

import React from 'react';
import {useIntl} from 'react-intl';

import logo from 'images/bb-logo.png';

export default function LoginGitlabIcon(props: React.HTMLAttributes<HTMLSpanElement>) {
    const {formatMessage} = useIntl();

    return (
        <span {...props}>
            <img
                src={logo}
                width='17'
                height='17'
                alt={formatMessage({id: 'generic_icons.login.gitlab', defaultMessage: 'BinaryBeach.io Icon'})}
                style={{borderRadius: '2px', objectFit: 'contain'}}
            />
        </span>
    );
}
